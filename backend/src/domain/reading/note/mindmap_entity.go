package note

import (
	"bytes"
	"encoding/json"
	"strings"
	"time"

	"github.com/shanglihong/wasteland/backend/src/utils"
)

const (
	// MaxMindmapDataBytes 单本书籍全局思维导图清洗后 JSON 最大体积（512KB）。
	MaxMindmapDataBytes = 512 * 1024
	// MaxMindmapNodes 单本书籍全局思维导图最大节点数。
	MaxMindmapNodes = 1000
	// MaxMindmapDepth 单本书籍全局思维导图最大嵌套深度（防止超深 JSON 栈溢出）。
	MaxMindmapDepth = 64
	// maxNoteEntityIDLen 笔记子领域关联的 user_id / book_id 最大长度。
	maxNoteEntityIDLen = 64
)

// BookMindmap 表示单本书籍的全局思维导图聚合实体（一书一图）。
type BookMindmap struct {
	ID        uint64
	BookID    string
	UserID    string
	Version   uint32
	NodeCount int
	DataJSON  json.RawMessage
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate 校验书籍思维导图实体不变式。
func (m *BookMindmap) Validate() error {
	if m == nil {
		return ErrInvalidBookMindmap
	}
	if !utils.IsStrictToken(m.BookID, maxNoteEntityIDLen) ||
		!utils.IsStrictToken(m.UserID, maxNoteEntityIDLen) {
		return ErrInvalidBookMindmap
	}
	if m.Version == 0 || m.NodeCount < 1 || m.NodeCount > MaxMindmapNodes {
		return ErrInvalidBookMindmap
	}
	if len(m.DataJSON) == 0 || len(m.DataJSON) > MaxMindmapDataBytes || !json.Valid(m.DataJSON) {
		return ErrInvalidBookMindmap
	}
	if m.CreatedAt.IsZero() || m.UpdatedAt.IsZero() {
		return ErrInvalidBookMindmap
	}
	return nil
}

// NormalizeMindmapData 清洗并校验 mind-elixir 树形 JSON：
// 1. 校验体积 <= 512KB 且为合法 JSON 对象；
// 2. 仅保留白名单顶层键（nodeData / direction / arrows / summaries），剔除前端运行态无关字段（如 theme）；
// 3. 递归校验 nodeData 根节点及子节点均含合法非空 id，根节点含非空 topic，并统计总节点数（1..1000）与深度（<= 64）。
func NormalizeMindmapData(raw json.RawMessage) (json.RawMessage, int, error) {
	if len(raw) == 0 || len(raw) > MaxMindmapDataBytes {
		return nil, 0, ErrInvalidBookMindmap
	}
	var root map[string]json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil || len(root) == 0 {
		return nil, 0, ErrInvalidBookMindmap
	}

	rawNodeData, ok := root["nodeData"]
	if !ok || len(rawNodeData) == 0 {
		return nil, 0, ErrInvalidBookMindmap
	}
	var nodeTree map[string]any
	if err := json.Unmarshal(rawNodeData, &nodeTree); err != nil || len(nodeTree) == 0 {
		return nil, 0, ErrInvalidBookMindmap
	}

	nodeCount, err := validateMindmapNodeTree(nodeTree, 1, 0)
	if err != nil || nodeCount < 1 || nodeCount > MaxMindmapNodes {
		return nil, 0, ErrInvalidBookMindmap
	}

	cleaned := make(map[string]json.RawMessage, 4)
	cleaned["nodeData"] = rawNodeData
	if val, exists := root["direction"]; exists {
		trimmed := bytes.TrimSpace(val)
		if len(trimmed) > 0 && string(trimmed) != "null" {
			var dir int
			if err := json.Unmarshal(trimmed, &dir); err != nil || dir < 0 || dir > 2 {
				return nil, 0, ErrInvalidBookMindmap
			}
			cleaned["direction"] = trimmed
		}
	}
	for _, key := range []string{"arrows", "summaries"} {
		val, exists := root[key]
		if !exists {
			continue
		}
		trimmed := bytes.TrimSpace(val)
		if len(trimmed) == 0 || string(trimmed) == "null" {
			continue
		}
		var list []json.RawMessage
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, 0, ErrInvalidBookMindmap
		}
		cleaned[key] = trimmed
	}

	encoded, err := json.Marshal(cleaned)
	if err != nil || len(encoded) == 0 || len(encoded) > MaxMindmapDataBytes {
		return nil, 0, ErrInvalidBookMindmap
	}
	return json.RawMessage(encoded), nodeCount, nil
}

// ExtractMindmapNodeIDs 从已规范化的思维导图 JSON 中提取全部有效节点 ID 列表（供保存导图时清理孤立挂载关联）。
func ExtractMindmapNodeIDs(raw json.RawMessage) []string {
	var root struct {
		NodeData map[string]any `json:"nodeData"`
	}
	if err := json.Unmarshal(raw, &root); err != nil || len(root.NodeData) == 0 {
		return nil
	}
	var ids []string
	var walk func(node map[string]any, depth int)
	walk = func(node map[string]any, depth int) {
		if depth > MaxMindmapDepth || node == nil {
			return
		}
		if id, ok := node["id"].(string); ok {
			if trimmed := strings.TrimSpace(id); trimmed != "" {
				ids = append(ids, trimmed)
			}
		}
		children, ok := node["children"].([]any)
		if !ok {
			return
		}
		for _, child := range children {
			if childMap, ok := child.(map[string]any); ok {
				walk(childMap, depth+1)
			}
		}
	}
	walk(root.NodeData, 1)
	return ids
}

func validateMindmapNodeTree(node map[string]any, depth int, acc int) (int, error) {
	if depth > MaxMindmapDepth {
		return 0, ErrInvalidBookMindmap
	}
	idVal, ok := node["id"].(string)
	if !ok || strings.TrimSpace(idVal) == "" {
		return 0, ErrInvalidBookMindmap
	}
	topicVal, hasTopic := node["topic"].(string)
	if depth == 1 && (!hasTopic || strings.TrimSpace(topicVal) == "") {
		return 0, ErrInvalidBookMindmap
	}

	count := acc + 1
	if count > MaxMindmapNodes {
		return 0, ErrInvalidBookMindmap
	}

	rawChildren, exists := node["children"]
	if !exists || rawChildren == nil {
		return count, nil
	}
	children, ok := rawChildren.([]any)
	if !ok {
		return 0, ErrInvalidBookMindmap
	}
	for _, item := range children {
		childMap, ok := item.(map[string]any)
		if !ok {
			return 0, ErrInvalidBookMindmap
		}
		var err error
		count, err = validateMindmapNodeTree(childMap, depth+1, count)
		if err != nil {
			return 0, err
		}
	}
	return count, nil
}
