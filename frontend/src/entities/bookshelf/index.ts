import './ui/tagTone.css';

export type {
  BookConcept,
  BookConceptInput,
  BookCoverTone,
  BookFolder,
  BookNote,
  BookStatus,
  BookStatusFilter,
  BookshelfSnapshot,
  CreateShelfBookParams,
  EmotionMood,
  FetchShelfBooksParams,
  FetchWeReadBooksParams,
  FolderHeading,
  NoteSource,
  NoteType,
  ShelfBook,
  ShelfBooksListResult,
  ShelfTag,
  ShelfTagTone,
  WeReadCatalogBook,
} from './model/types';
export {
  BOOKSHELF_ERROR_CODES,
  MAX_BOOK_CONCEPTS,
  MAX_CONCEPT_DESCRIPTION_LENGTH,
  MAX_CONCEPT_NAME_LENGTH,
  MAX_READING_BOOKS,
  MAX_READING_GOAL_LENGTH,
  MAX_SHELF_TAGS,
  MAX_TAG_NAME_LENGTH,
} from './model/types';
export {
  createShelfBook,
  deleteShelfBook,
  fetchShelfBookDetail,
  fetchShelfBooks,
  replaceShelfBookTags,
  updateShelfBookGoal,
  updateShelfBookStatus,
} from './api/shelfBooksApi';
export {
  createBookConceptApi,
  deleteBookConceptApi,
  updateBookConceptApi,
} from './api/bookConceptsApi';
export {
  fetchBookMindmap,
  sanitizeMindmapData,
  saveBookMindmap,
  type BookMindmapSnapshot,
  type SaveBookMindmapParams,
} from './api/bookMindmapApi';
export {
  syncBookNotesApi,
  type BookNotesSyncResult,
  type SyncBookNotesParams,
} from './api/bookNotesSyncApi';
export {
  createBookFolderApi,
  createBookFolderHeadingApi,
  createBookNoteApi,
  deleteBookFolderApi,
  deleteBookFolderHeadingApi,
  deleteBookNoteApi,
  fetchBookFolderContentApi,
  fetchBookFoldersApi,
  fetchReadingNotesApi,
  linkBookNoteMindmapNodeApi,
  moveBookNotePositionApi,
  renameBookFolderApi,
  renameBookFolderHeadingApi,
  unlinkBookNoteMindmapNodeApi,
  updateBookNoteApi,
  type BookFolderContentPayload,
  type CreateBookFolderHeadingPayload,
  type CreateBookNotePayload,
  type FetchReadingNotesParams,
  type MoveBookNotePositionPayload,
  type ReadingNotesListResult,
  type UpdateBookNotePatchPayload,
} from './api/bookFoldersApi';
export {
  fetchReadingConnectors,
  updateWeReadImportConnector,
} from './api/connectorsApi';
export {
  createShelfTagApi,
  deleteShelfTagApi,
  fetchShelfTags,
  renameShelfTagApi,
} from './api/shelfTagsApi';
export { fetchWeReadBooks } from './api/wereadBooksApi';
export {
  resolveBookshelfApiError,
  type BookshelfApiErrorKind,
  type ResolvedBookshelfApiError,
} from './lib/error';
export {
  EMOTION_MOOD_LABELS,
  EMOTION_MOODS,
  MAX_FOLDER_NAME_LENGTH,
  MAX_HEADING_TITLE_LENGTH,
  MAX_NOTE_ANSWER_LENGTH,
  MAX_NOTE_CONTENT_LENGTH,
  MAX_NOTE_QUOTE_LENGTH,
  NOTE_TYPE_LABELS,
  NOTE_TYPES,
  moveBookNoteToHeading,
  removeBookFolder,
  removeBookFromShelf,
  removeBookNote,
  removeFolderHeading,
  syncBookConcepts,
  syncBookFolderContent,
  syncBookFolders,
  syncBookNotes,
  syncShelfBooks,
  syncShelfTags,
  updateBookMindmap,
  upsertBookFolder,
  upsertBookNote,
  upsertFolderHeading,
  upsertShelfBook,
  useBookshelf,
  type UpsertShelfBookOptions,
  type EmotionMoodMeta,
  type MoveBookNoteOptions,
  type NoteTypeMeta,
} from './model/store';
export {
  DEFAULT_WEREAD_FALLBACK_FOLDER,
  resetReadingConnectors,
  syncReadingConnectors,
  useReadingConnectors,
  type ReadingConnectorsConfig,
  type WeReadImportConfig,
} from './model/connectors';
export {
  resolveBookTags,
  type BookshelfStatusCounts,
} from './lib/filters';
export {
  BookCover,
  type BookCoverProps,
  type BookCoverSize,
} from './ui/BookCover';
export {
  BookShelfCard,
  type BookShelfCardProps,
} from './ui/BookShelfCard';
export {
  EmotionMoodIcon,
  NoteTypeIcon,
  type EmotionMoodIconProps,
  type NoteTypeIconProps,
} from './ui/NoteTypeIcon';
