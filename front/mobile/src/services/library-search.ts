import { router } from 'expo-router';
import { SearchField } from '../api/types/books';
import { useSearch } from '../stores/use-search';

/** Opens the library search already searching text (a title or an author). */
export function openLibrarySearch(text: string, field: SearchField = 'title') {
  const search = useSearch.getState();
  search.setQuery(text);
  useSearch.setState({ field });
  void search.search();
  router.push('/search');
}

/** Opens the books of an author: by Open Library key when known, otherwise by name. */
export function openAuthor(name: string, authorKey?: string) {
  router.push({ pathname: '/author-works', params: { name, authorKey: authorKey ?? '' } });
}

/** Authors of a library or catalog author field: "A; B", "A, B & C" or "A and B". */
export function splitAuthors(author: string): string[] {
  const parts = author.includes(';')
    ? author.split(';')
    : author.split(/\s*(?:&|\band\b|\by\b)\s*/);
  const names = parts.map((p) => p.trim()).filter(Boolean);
  return [...new Set(names)];
}
