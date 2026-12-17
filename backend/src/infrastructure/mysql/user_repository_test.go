package mysql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	commonauth "github.com/shanglihong/wasteland/backend/src/common/auth"
	domainuser "github.com/shanglihong/wasteland/backend/src/domain/user"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestUserModelMapping(t *testing.T) {
	now := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)

	uDO := userDO{
		ID:          10,
		UserID:      "9876543210",
		DisplayName: "王五",
		AvatarURL:   "https://example.com/u.png",
		Email:       "wangwu@example.com",
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	idDOs := []userIdentityDO{
		{
			ID:                20,
			UserID:            "9876543210",
			Provider:          "feishu",
			ProviderOpenID:    "ou_1",
			ProviderUnionID:   "on_1",
			ProviderTenantKey: "tk_1",
			CreatedAt:         now,
			UpdatedAt:         now,
		},
	}

	got, err := toDomainUser(uDO, idDOs, nil, nil)
	if err != nil {
		t.Fatalf("toDomainUser() unexpected error: %v", err)
	}
	if got.ID != 10 || got.UserID != "9876543210" || got.Status != domainuser.StatusActive {
		t.Fatalf("unexpected mapped user: %+v", got)
	}
	if len(got.Identities) != 1 || got.Identities[0].ID != 20 || got.Identities[0].Provider != commonauth.ProviderFeishu {
		t.Fatalf("unexpected mapped identities: %+v", got.Identities)
	}

	backDO := toUserDO(got)
	if backDO.ID != 10 || backDO.UserID != "9876543210" || backDO.Status != "active" {
		t.Fatalf("unexpected userDO roundtrip: %+v", backDO)
	}
	backIDDO := toUserIdentityDO(got.Identities[0])
	if backIDDO.ID != 20 || backIDDO.Provider != "feishu" || backIDDO.ProviderOpenID != "ou_1" {
		t.Fatalf("unexpected userIdentityDO roundtrip: %+v", backIDDO)
	}

	invalidStatusDO := uDO
	invalidStatusDO.Status = "unknown"
	if _, err := toDomainUser(invalidStatusDO, nil, nil, nil); err == nil || errors.Is(err, domainuser.ErrInvalidUser) {
		t.Fatalf("invalid stored status error = %v, want non-sentinel internal error", err)
	}

	invalidProviderDOs := []userIdentityDO{{
		ID:             21,
		UserID:         "9876543210",
		Provider:       "github",
		ProviderOpenID: "gh_1",
		CreatedAt:      now,
		UpdatedAt:      now,
	}}
	if _, err := toDomainUser(uDO, invalidProviderDOs, nil, nil); err == nil || errors.Is(err, domainuser.ErrInvalidIdentity) {
		t.Fatalf("invalid stored provider error = %v, want non-sentinel internal error", err)
	}

	validCredDOs := []userCredentialDO{{
		ID:               30,
		UserID:           "9876543210",
		Provider:         "weread",
		SecretCiphertext: "enc_payload",
		SecretMask:       "wrk-••••••••a1b2",
		CreatedAt:        now,
		UpdatedAt:        now,
	}}
	withCred, err := toDomainUser(uDO, idDOs, validCredDOs, nil)
	if err != nil {
		t.Fatalf("toDomainUser(with credentials) unexpected error: %v", err)
	}
	cred, ok := withCred.Credential(domainuser.CredentialProviderWeRead)
	if !ok || cred.ID != 30 || cred.SecretCiphertext != "enc_payload" || cred.SecretMask != "wrk-••••••••a1b2" {
		t.Fatalf("unexpected mapped credential: (%+v, ok=%v)", cred, ok)
	}
	backCredDO := toUserCredentialDO(&cred)
	if backCredDO.ID != 30 || backCredDO.Provider != "weread" || backCredDO.SecretCiphertext != "enc_payload" {
		t.Fatalf("unexpected userCredentialDO roundtrip: %+v", backCredDO)
	}

	invalidCredDOs := []userCredentialDO{{
		ID:               31,
		UserID:           "9876543210",
		Provider:         "unknown_provider",
		SecretCiphertext: "enc",
		SecretMask:       "mask",
		CreatedAt:        now,
		UpdatedAt:        now,
	}}
	if _, err := toDomainUser(uDO, idDOs, invalidCredDOs, nil); err == nil || errors.Is(err, domainuser.ErrInvalidCredential) {
		t.Fatalf("invalid stored credential provider error = %v, want non-sentinel internal error", err)
	}
}

func TestIsDuplicateKeyError(t *testing.T) {
	if isDuplicateKeyError(nil) {
		t.Fatal("expected nil not to be duplicate key error")
	}
	if !isDuplicateKeyError(gorm.ErrDuplicatedKey) {
		t.Fatal("expected gorm.ErrDuplicatedKey to match")
	}
	if !isDuplicateKeyError(&mysqldriver.MySQLError{Number: 1062, Message: "Duplicate entry"}) {
		t.Fatal("expected MySQL 1062 error to match")
	}
	if isDuplicateKeyError(&mysqldriver.MySQLError{Number: 1045, Message: "Access denied"}) {
		t.Fatal("expected MySQL 1045 error not to match")
	}
}

func TestNewRepositoryValidation(t *testing.T) {
	if _, err := NewUserRepository(nil); err == nil {
		t.Fatal("NewUserRepository(nil) expected error")
	}
}

func TestUserRepositoryWorkflow(t *testing.T) {
	now := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)

	t.Run("create manages internal transaction and queries by user_id and identity", func(t *testing.T) {
		fake := newFakeMySQLState()
		client := openFakeClient(t, fake)
		repo, err := NewUserRepository(client)
		if err != nil {
			t.Fatalf("NewUserRepository() error: %v", err)
		}

		identity, err := domainuser.NewIdentity("500001", commonauth.ProviderFeishu, "ou_tx_1", "on_tx_1", "tk_tx_1", now, now)
		if err != nil {
			t.Fatalf("NewIdentity() error: %v", err)
		}
		u, err := domainuser.NewUser("500001", "事务用户", "https://example.com/1.png", "tx@example.com", domainuser.StatusActive, []domainuser.Identity{identity}, now, now)
		if err != nil {
			t.Fatalf("NewUser() error: %v", err)
		}

		if err := repo.Create(context.Background(), u); err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}
		if fake.txCommits != 1 || fake.txRollbacks != 0 {
			t.Fatalf("expected 1 commit and 0 rollbacks, got commits=%d rollbacks=%d", fake.txCommits, fake.txRollbacks)
		}
		if u.ID == 0 || len(u.Identities) != 1 || u.Identities[0].ID == 0 {
			t.Fatalf("expected auto-increment IDs to be populated, got user=%+v", u)
		}

		byUserID, err := repo.FindByUserID(context.Background(), "500001")
		if err != nil {
			t.Fatalf("FindByUserID() unexpected error: %v", err)
		}
		if byUserID.UserID != "500001" || byUserID.DisplayName != "事务用户" || len(byUserID.Identities) != 1 {
			t.Fatalf("unexpected user from FindByUserID: %+v", byUserID)
		}

		byIdentity, err := repo.FindByIdentity(context.Background(), commonauth.ProviderFeishu, "ou_tx_1")
		if err != nil {
			t.Fatalf("FindByIdentity() unexpected error: %v", err)
		}
		if byIdentity.UserID != "500001" || byIdentity.Identities[0].OpenID != "ou_tx_1" {
			t.Fatalf("unexpected user from FindByIdentity: %+v", byIdentity)
		}

		if _, err := repo.FindByUserID(context.Background(), "missing"); !errors.Is(err, domainuser.ErrUserNotFound) {
			t.Fatalf("FindByUserID(missing) error = %v, want ErrUserNotFound", err)
		}
		if _, err := repo.FindByIdentity(context.Background(), commonauth.ProviderFeishu, "missing"); !errors.Is(err, domainuser.ErrUserNotFound) {
			t.Fatalf("FindByIdentity(missing) error = %v, want ErrUserNotFound", err)
		}
	})

	t.Run("create succeeds when optional string fields are empty", func(t *testing.T) {
		fake := newFakeMySQLState()
		client := openFakeClient(t, fake)
		repo, _ := NewUserRepository(client)

		identity, err := domainuser.NewIdentity("500003", commonauth.ProviderFeishu, "ou_empty_opt", "", "", now, now)
		if err != nil {
			t.Fatalf("NewIdentity() error: %v", err)
		}
		u, err := domainuser.NewUser("500003", "无可选字段用户", "", "", domainuser.StatusActive, []domainuser.Identity{identity}, now, now)
		if err != nil {
			t.Fatalf("NewUser() error: %v", err)
		}

		if err := repo.Create(context.Background(), u); err != nil {
			t.Fatalf("Create() with empty optional fields unexpected error: %v", err)
		}
		got, err := repo.FindByUserID(context.Background(), "500003")
		if err != nil {
			t.Fatalf("FindByUserID() unexpected error: %v", err)
		}
		if got.AvatarURL != "" || got.Email != "" || got.Identities[0].UnionID != "" || got.Identities[0].TenantKey != "" {
			t.Fatalf("expected empty optional fields to round-trip cleanly, got %+v", got)
		}
	})

	t.Run("identity duplicate key rolls back transaction and maps error", func(t *testing.T) {
		fake := newFakeMySQLState()
		fake.forceIdentityDup = true
		client := openFakeClient(t, fake)
		repo, _ := NewUserRepository(client)

		identity, _ := domainuser.NewIdentity("500002", commonauth.ProviderFeishu, "ou_dup", "", "", now, now)
		u, _ := domainuser.NewUser("500002", "冲突用户", "", "", domainuser.StatusActive, []domainuser.Identity{identity}, now, now)

		err := repo.Create(context.Background(), u)
		if !errors.Is(err, domainuser.ErrIdentityAlreadyBound) {
			t.Fatalf("expected ErrIdentityAlreadyBound, got %v", err)
		}
		if u.ID != 0 || u.Identities[0].ID != 0 {
			t.Fatalf("expected rolled-back entity IDs to remain 0, got user.ID=%d identity.ID=%d", u.ID, u.Identities[0].ID)
		}
		if fake.txRollbacks != 1 || fake.txCommits != 0 {
			t.Fatalf("expected 1 rollback and 0 commits, got rollbacks=%d commits=%d", fake.txRollbacks, fake.txCommits)
		}
		if _, err := repo.FindByUserID(context.Background(), "500002"); !errors.Is(err, domainuser.ErrUserNotFound) {
			t.Fatalf("expected rolled-back user not to persist, got err=%v", err)
		}
	})
}

// --- 轻量内存 fake database/sql/driver（仅用于单测，不依赖外部 MySQL 实例） ---

var (
	fakeDriverOnce sync.Once
	fakeDriverMu   sync.Mutex
	fakeStates     = make(map[string]*fakeMySQLState)
	fakeStateSeq   int
)

type fakeMySQLState struct {
	mu               sync.Mutex
	nextUserPK       uint64
	nextIdentityPK   uint64
	nextCredentialPK uint64
	nextPreferencePK uint64
	users            map[string]userDO
	identities       []userIdentityDO
	credentials      map[string]userCredentialDO
	preferences      map[string]userPreferenceDO
	txUsers          map[string]userDO
	txIdentities     []userIdentityDO
	inTx             bool
	txCommits        int
	txRollbacks      int
	forceIdentityDup bool
}

func newFakeMySQLState() *fakeMySQLState {
	return &fakeMySQLState{
		users:       make(map[string]userDO),
		credentials: make(map[string]userCredentialDO),
		preferences: make(map[string]userPreferenceDO),
	}
}

func openFakeClient(t *testing.T, state *fakeMySQLState) *Client {
	t.Helper()
	fakeDriverOnce.Do(func() {
		sql.Register("wasteland_fake_mysql", &fakeDriver{})
	})

	fakeDriverMu.Lock()
	fakeStateSeq++
	dsn := fmt.Sprintf("state_%d", fakeStateSeq)
	fakeStates[dsn] = state
	fakeDriverMu.Unlock()

	t.Cleanup(func() {
		fakeDriverMu.Lock()
		delete(fakeStates, dsn)
		fakeDriverMu.Unlock()
	})

	sqlDB, err := sql.Open("wasteland_fake_mysql", dsn)
	if err != nil {
		t.Fatalf("sql.Open(fake) error: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	gormDB, err := gorm.Open(gormmysql.New(gormmysql.Config{
		Conn:                      sqlDB,
		SkipInitializeWithVersion: true,
	}), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("gorm.Open(fake) error: %v", err)
	}
	return &Client{db: gormDB, sqlDB: sqlDB}
}

type fakeDriver struct{}

func (d *fakeDriver) Open(dsn string) (driver.Conn, error) {
	fakeDriverMu.Lock()
	state, ok := fakeStates[dsn]
	fakeDriverMu.Unlock()
	if !ok {
		return nil, errors.New("unknown fake state dsn")
	}
	return &fakeConn{state: state}, nil
}

type fakeConn struct {
	state *fakeMySQLState
}

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("not supported") }
func (c *fakeConn) Close() error                        { return nil }
func (c *fakeConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *fakeConn) BeginTx(_ context.Context, _ driver.TxOptions) (driver.Tx, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	c.state.inTx = true
	c.state.txUsers = make(map[string]userDO, len(c.state.users))
	for k, v := range c.state.users {
		c.state.txUsers[k] = v
	}
	c.state.txIdentities = append([]userIdentityDO(nil), c.state.identities...)
	return &fakeTx{state: c.state}, nil
}

type fakeTx struct{ state *fakeMySQLState }

func (t *fakeTx) Commit() error {
	t.state.mu.Lock()
	defer t.state.mu.Unlock()
	t.state.users = t.state.txUsers
	t.state.identities = t.state.txIdentities
	t.state.txUsers = nil
	t.state.txIdentities = nil
	t.state.inTx = false
	t.state.txCommits++
	return nil
}

func (t *fakeTx) Rollback() error {
	t.state.mu.Lock()
	defer t.state.mu.Unlock()
	t.state.txUsers = nil
	t.state.txIdentities = nil
	t.state.inTx = false
	t.state.txRollbacks++
	return nil
}

func (c *fakeConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	upper := strings.ToUpper(query)
	switch {
	case strings.Contains(upper, "INSERT INTO `USERS`"):
		userID := fmt.Sprint(args[0].Value)
		usersMap := c.state.activeUsers()
		if _, exists := usersMap[userID]; exists {
			return nil, &mysqldriver.MySQLError{Number: 1062, Message: "Duplicate entry for uk_user_id"}
		}
		c.state.nextUserPK++
		rec := userDO{
			ID:          c.state.nextUserPK,
			UserID:      userID,
			DisplayName: fmt.Sprint(args[1].Value),
			AvatarURL:   fmt.Sprint(args[2].Value),
			Email:       fmt.Sprint(args[3].Value),
			Status:      fmt.Sprint(args[4].Value),
			CreatedAt:   args[5].Value.(time.Time),
			UpdatedAt:   args[6].Value.(time.Time),
		}
		usersMap[userID] = rec
		return fakeResult(rec.ID), nil

	case strings.Contains(upper, "INSERT INTO `USER_IDENTITIES`"):
		if c.state.forceIdentityDup {
			return nil, &mysqldriver.MySQLError{Number: 1062, Message: "Duplicate entry for uk_provider_open_id"}
		}
		provider := fmt.Sprint(args[1].Value)
		openID := fmt.Sprint(args[2].Value)
		list := c.state.activeIdentities()
		for _, item := range list {
			if item.Provider == provider && item.ProviderOpenID == openID {
				return nil, &mysqldriver.MySQLError{Number: 1062, Message: "Duplicate entry for uk_provider_open_id"}
			}
		}
		c.state.nextIdentityPK++
		rec := userIdentityDO{
			ID:                c.state.nextIdentityPK,
			UserID:            fmt.Sprint(args[0].Value),
			Provider:          provider,
			ProviderOpenID:    openID,
			ProviderUnionID:   fmt.Sprint(args[3].Value),
			ProviderTenantKey: fmt.Sprint(args[4].Value),
			CreatedAt:         args[5].Value.(time.Time),
			UpdatedAt:         args[6].Value.(time.Time),
		}
		c.state.appendIdentity(rec)
		return fakeResult(rec.ID), nil

	case strings.Contains(upper, "INSERT INTO `USER_CREDENTIALS`"):
		userID := fmt.Sprint(args[0].Value)
		provider := fmt.Sprint(args[1].Value)
		ciphertext := fmt.Sprint(args[2].Value)
		mask := fmt.Sprint(args[3].Value)
		createdAt := args[4].Value.(time.Time)
		updatedAt := args[5].Value.(time.Time)

		key := userID + ":" + provider
		if existing, ok := c.state.credentials[key]; ok {
			if !strings.Contains(upper, "ON DUPLICATE KEY UPDATE") {
				return nil, &mysqldriver.MySQLError{Number: 1062, Message: "Duplicate entry for uk_user_provider"}
			}
			existing.SecretCiphertext = ciphertext
			existing.SecretMask = mask
			existing.UpdatedAt = updatedAt
			c.state.credentials[key] = existing
			return fakeResult(existing.ID), nil
		}

		c.state.nextCredentialPK++
		rec := userCredentialDO{
			ID:               c.state.nextCredentialPK,
			UserID:           userID,
			Provider:         provider,
			SecretCiphertext: ciphertext,
			SecretMask:       mask,
			CreatedAt:        createdAt,
			UpdatedAt:        updatedAt,
		}
		c.state.credentials[key] = rec
		return fakeResult(rec.ID), nil

	case strings.Contains(upper, "DELETE FROM `USER_CREDENTIALS`"):
		userID := fmt.Sprint(args[0].Value)
		provider := fmt.Sprint(args[1].Value)
		delete(c.state.credentials, userID+":"+provider)
		return fakeResult(0), nil

	case strings.Contains(upper, "INSERT INTO `USER_PREFERENCES`"):
		userID := fmt.Sprint(args[0].Value)
		quickLinks := toNullableString(args[1].Value)
		searchEngines := toNullableString(args[2].Value)
		createdAt := args[3].Value.(time.Time)
		updatedAt := args[4].Value.(time.Time)

		if existing, ok := c.state.preferences[userID]; ok {
			if !strings.Contains(upper, "ON DUPLICATE KEY UPDATE") {
				return nil, &mysqldriver.MySQLError{Number: 1062, Message: "Duplicate entry for uk_user_id"}
			}
			if strings.Contains(upper, "`QUICK_LINKS_JSON`=VALUES(`QUICK_LINKS_JSON`)") {
				existing.QuickLinksJSON = quickLinks
			}
			if strings.Contains(upper, "`SEARCH_ENGINES_JSON`=VALUES(`SEARCH_ENGINES_JSON`)") {
				existing.SearchEnginesJSON = searchEngines
			}
			existing.UpdatedAt = updatedAt
			c.state.preferences[userID] = existing
			return fakeResult(existing.ID), nil
		}

		c.state.nextPreferencePK++
		rec := userPreferenceDO{
			ID:                c.state.nextPreferencePK,
			UserID:            userID,
			QuickLinksJSON:    quickLinks,
			SearchEnginesJSON: searchEngines,
			CreatedAt:         createdAt,
			UpdatedAt:         updatedAt,
		}
		c.state.preferences[userID] = rec
		return fakeResult(rec.ID), nil

	case strings.Contains(upper, "UPDATE `USER_PREFERENCES`"):
		userID := fmt.Sprint(args[len(args)-1].Value)
		existing, ok := c.state.preferences[userID]
		if !ok {
			return fakeResult(0), nil
		}
		if strings.Contains(upper, "`QUICK_LINKS_JSON`=?") {
			existing.QuickLinksJSON = nil
		}
		if strings.Contains(upper, "`SEARCH_ENGINES_JSON`=?") {
			existing.SearchEnginesJSON = nil
		}
		for _, a := range args {
			if ts, ok := a.Value.(time.Time); ok {
				existing.UpdatedAt = ts
			}
		}
		c.state.preferences[userID] = existing
		return fakeResult(existing.ID), nil
	}
	return fakeResult(0), nil
}

func (c *fakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	upper := strings.ToUpper(query)
	switch {
	case strings.Contains(upper, "FROM `USERS`"):
		userID := fmt.Sprint(args[0].Value)
		rec, ok := c.state.activeUsers()[userID]
		cols := []string{"id", "user_id", "display_name", "avatar_url", "email", "status", "created_at", "updated_at"}
		if !ok {
			return &fakeRows{cols: cols}, nil
		}
		return &fakeRows{
			cols: cols,
			data: [][]driver.Value{{rec.ID, rec.UserID, rec.DisplayName, rec.AvatarURL, rec.Email, rec.Status, rec.CreatedAt, rec.UpdatedAt}},
		}, nil

	case strings.Contains(upper, "FROM `USER_IDENTITIES`") && strings.Contains(upper, "PROVIDER_OPEN_ID"):
		provider := fmt.Sprint(args[0].Value)
		openID := fmt.Sprint(args[1].Value)
		cols := []string{"id", "user_id", "provider", "provider_open_id", "provider_union_id", "provider_tenant_key", "created_at", "updated_at"}
		for _, rec := range c.state.activeIdentities() {
			if rec.Provider == provider && rec.ProviderOpenID == openID {
				return &fakeRows{
					cols: cols,
					data: [][]driver.Value{{rec.ID, rec.UserID, rec.Provider, rec.ProviderOpenID, rec.ProviderUnionID, rec.ProviderTenantKey, rec.CreatedAt, rec.UpdatedAt}},
				}, nil
			}
		}
		return &fakeRows{cols: cols}, nil

	case strings.Contains(upper, "FROM `USER_IDENTITIES`"):
		userID := fmt.Sprint(args[0].Value)
		cols := []string{"id", "user_id", "provider", "provider_open_id", "provider_union_id", "provider_tenant_key", "created_at", "updated_at"}
		var rows [][]driver.Value
		for _, rec := range c.state.activeIdentities() {
			if rec.UserID == userID {
				rows = append(rows, []driver.Value{rec.ID, rec.UserID, rec.Provider, rec.ProviderOpenID, rec.ProviderUnionID, rec.ProviderTenantKey, rec.CreatedAt, rec.UpdatedAt})
			}
		}
		return &fakeRows{cols: cols, data: rows}, nil

	case strings.Contains(upper, "FROM `USER_CREDENTIALS`") && strings.Contains(upper, "INNER JOIN USERS"):
		provider := fmt.Sprint(args[0].Value)
		status := fmt.Sprint(args[1].Value)
		cols := []string{"id", "user_id", "provider", "secret_ciphertext", "secret_mask", "created_at", "updated_at"}
		var matched []userCredentialDO
		usersMap := c.state.activeUsers()
		for _, rec := range c.state.credentials {
			if rec.Provider != provider {
				continue
			}
			u, ok := usersMap[rec.UserID]
			if !ok || u.Status != status {
				continue
			}
			matched = append(matched, rec)
		}
		sort.Slice(matched, func(i, j int) bool { return matched[i].ID < matched[j].ID })
		rows := make([][]driver.Value, 0, len(matched))
		for _, rec := range matched {
			rows = append(rows, []driver.Value{rec.ID, rec.UserID, rec.Provider, rec.SecretCiphertext, rec.SecretMask, rec.CreatedAt, rec.UpdatedAt})
		}
		return &fakeRows{cols: cols, data: rows}, nil

	case strings.Contains(upper, "FROM `USER_CREDENTIALS`"):
		userID := fmt.Sprint(args[0].Value)
		cols := []string{"id", "user_id", "provider", "secret_ciphertext", "secret_mask", "created_at", "updated_at"}
		var rows [][]driver.Value
		for _, rec := range c.state.credentials {
			if rec.UserID == userID {
				rows = append(rows, []driver.Value{rec.ID, rec.UserID, rec.Provider, rec.SecretCiphertext, rec.SecretMask, rec.CreatedAt, rec.UpdatedAt})
			}
		}
		return &fakeRows{cols: cols, data: rows}, nil

	case strings.Contains(upper, "FROM `USER_PREFERENCES`"):
		userID := fmt.Sprint(args[0].Value)
		cols := []string{"id", "user_id", "quick_links_json", "search_engines_json", "created_at", "updated_at"}
		rec, ok := c.state.preferences[userID]
		if !ok {
			return &fakeRows{cols: cols}, nil
		}
		var qlVal, seVal driver.Value
		if rec.QuickLinksJSON != nil {
			qlVal = *rec.QuickLinksJSON
		}
		if rec.SearchEnginesJSON != nil {
			seVal = *rec.SearchEnginesJSON
		}
		return &fakeRows{
			cols: cols,
			data: [][]driver.Value{{rec.ID, rec.UserID, qlVal, seVal, rec.CreatedAt, rec.UpdatedAt}},
		}, nil
	}
	return &fakeRows{}, nil
}

func toNullableString(v any) *string {
	if v == nil {
		return nil
	}
	s := fmt.Sprint(v)
	return &s
}

func (s *fakeMySQLState) activeUsers() map[string]userDO {
	if s.inTx {
		return s.txUsers
	}
	return s.users
}

func (s *fakeMySQLState) activeIdentities() []userIdentityDO {
	if s.inTx {
		return s.txIdentities
	}
	return s.identities
}

func (s *fakeMySQLState) appendIdentity(rec userIdentityDO) {
	if s.inTx {
		s.txIdentities = append(s.txIdentities, rec)
		return
	}
	s.identities = append(s.identities, rec)
}

type fakeResult uint64

func (r fakeResult) LastInsertId() (int64, error) { return int64(r), nil }
func (r fakeResult) RowsAffected() (int64, error) { return 1, nil }

type fakeRows struct {
	cols []string
	data [][]driver.Value
	idx  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.idx])
	r.idx++
	return nil
}
