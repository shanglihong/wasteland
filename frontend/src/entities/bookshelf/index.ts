import './ui/tagTone.css';

export type {
  AddShelfBookInput,
  BookConcept,
  BookConceptInput,
  BookCoverTone,
  BookFolder,
  BookStatus,
  BookStatusFilter,
  BookshelfSnapshot,
  ShelfBook,
  ShelfTag,
  ShelfTagTone,
  WeReadCatalogBook,
} from './model/types';
export {
  MAX_CONCEPT_DESCRIPTION_LENGTH,
  MAX_CONCEPT_NAME_LENGTH,
  MAX_FOLDER_NAME_LENGTH,
  WEREAD_CATALOG_BOOKS,
  addBookConcept,
  addBookFolder,
  addBookFromWeRead,
  createShelfTag,
  deleteBookConcept,
  deleteShelfTag,
  removeBookFromShelf,
  renameShelfTag,
  setBookStatus,
  updateBookConcept,
  updateBookMindmap,
  updateBookReadingGoal,
  updateBookTags,
  useBookshelf,
  type ConceptMutationResult,
  type FolderMutationResult,
  type TagMutationResult,
} from './model/store';
export {
  countBooksByStatus,
  countBooksByTag,
  filterShelfBooks,
  resolveBookTags,
  type BookshelfFilterCriteria,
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
