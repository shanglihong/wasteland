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
  CreateBookNoteInput,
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
  UpdateBookNoteInput,
  WeReadCatalogBook,
} from './model/types';
export {
  BOOKSHELF_ERROR_CODES,
  MAX_READING_BOOKS,
  MAX_READING_GOAL_LENGTH,
  MAX_SHELF_TAGS,
  MAX_TAG_NAME_LENGTH,
} from './model/types';
export {
  createShelfBook,
  deleteShelfBook,
  fetchShelfBooks,
  replaceShelfBookTags,
  updateShelfBookStatus,
} from './api/shelfBooksApi';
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
  MAX_CONCEPT_DESCRIPTION_LENGTH,
  MAX_CONCEPT_NAME_LENGTH,
  MAX_FOLDER_NAME_LENGTH,
  MAX_HEADING_TITLE_LENGTH,
  MAX_NOTE_ANSWER_LENGTH,
  MAX_NOTE_CONTENT_LENGTH,
  MAX_NOTE_QUOTE_LENGTH,
  NOTE_TYPE_LABELS,
  NOTE_TYPES,
  addBookConcept,
  addBookFolder,
  addBookNote,
  addFolderHeading,
  deleteBookConcept,
  deleteBookFolder,
  deleteBookNote,
  deleteFolderHeading,
  moveBookNoteToHeading,
  removeBookFromShelf,
  renameBookFolder,
  renameFolderHeading,
  syncShelfBooks,
  syncShelfTags,
  toggleBookNoteMindmapLink,
  toggleNoteActionDone,
  toggleNoteQuestionResolved,
  toggleNoteStar,
  updateBookConcept,
  updateBookMindmap,
  updateBookNote,
  updateBookReadingGoal,
  updateNoteAnswer,
  upsertShelfBook,
  useBookshelf,
  type ConceptMutationResult,
  type EmotionMoodMeta,
  type FolderMutationResult,
  type HeadingMutationResult,
  type MoveBookNoteOptions,
  type NoteMutationResult,
  type NoteTypeMeta,
} from './model/store';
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
