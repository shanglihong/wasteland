import type React from 'react';

export interface SearchCommandBase {
  id: string;
  trigger: string;
  aliases?: readonly string[];
  label: string;
  description: string;
  icon: React.ReactNode;
  ariaLabel?: string;
}

export interface SearchActionCommand extends SearchCommandBase {
  kind: 'action';
  onExecute: () => void;
}

export interface SearchInputCommand extends SearchCommandBase {
  kind: 'input';
  placeholder: string;
  submitLabel?: string;
  multiline?: boolean;
  stayInMode?: boolean;
  onSubmit: (value: string) => void;
  onEmptySubmit?: () => void;
}

export type SearchCommand = SearchActionCommand | SearchInputCommand;

export function isSlashTriggered(rawValue: string): boolean {
  return rawValue.startsWith('/') || rawValue.startsWith('、');
}

function normalizeSlashLead(rawValue: string): string {
  return rawValue.startsWith('、') ? `/${rawValue.slice(1)}` : rawValue;
}

export function matchQuickInputCommand(
  rawValue: string,
  commands: readonly SearchCommand[],
): {
  command: SearchInputCommand;
  remainder: string;
} | null {
  const normalized = normalizeSlashLead(rawValue);
  const match = normalized.match(/^(\/[a-zA-Z]+)\s(.*)$/s);
  if (!match) {
    return null;
  }
  const prefix = match[1].toLowerCase();
  const remainder = match[2];
  const command = commands.find(
    (item): item is SearchInputCommand =>
      item.kind === 'input' &&
      (item.trigger.toLowerCase() === prefix ||
        (item.aliases?.some((alias) => alias.toLowerCase() === prefix) ??
          false)),
  );
  if (!command) {
    return null;
  }
  return { command, remainder };
}

export function filterSearchCommands(
  rawQuery: string,
  commands: readonly SearchCommand[],
): readonly SearchCommand[] {
  const normalized = normalizeSlashLead(rawQuery.trim()).toLowerCase();
  if (!normalized.startsWith('/')) {
    return [];
  }
  const keyword = normalized.slice(1);
  return commands.filter(
    (item) =>
      item.trigger.toLowerCase().startsWith(normalized) ||
      (item.aliases?.some((alias) =>
        alias.toLowerCase().startsWith(normalized),
      ) ??
        false) ||
      (keyword.length > 0 && item.label.toLowerCase().includes(keyword)),
  );
}
