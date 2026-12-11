import { http } from './http-client';
import {
  DownloadResponse,
  KoboLinkResponse,
  RetryUploadResponse,
  SourceDTO,
  UploadListQuery,
  UploadListResponse,
  UploadRequestDTO,
} from './types/uploads';

export const uploadsApi = {
  request: (body: UploadRequestDTO) => http.post<SourceDTO[]>('/uploads/request', body),
  /** Confirms a file (after its PUT) or a library item. Never call it on a folder. */
  done: (sourceId: string) => http.patch<void>(`/uploads/done/${encodeURIComponent(sourceId)}`),
  /** New PUT url for a file never confirmed; it keeps its folder, so a join still completes. */
  retry: (sourceId: string) =>
    http.post<RetryUploadResponse>(`/uploads/${encodeURIComponent(sourceId)}/retry`),
  /** Cancels the upload rooted at sourceId: what wasn't finished stops. */
  cancel: (sourceId: string) => http.post<void>(`/uploads/${encodeURIComponent(sourceId)}/cancel`),
  list: (query: UploadListQuery = {}) =>
    http.get<UploadListResponse>('/uploads', { query: { ...query } }),
  download: (sourceId: string) =>
    http.get<DownloadResponse>(`/uploads/${encodeURIComponent(sourceId)}/download`),
  koboLink: () => http.get<KoboLinkResponse>('/uploads/kobo-link'),
  /** A new Kobo link; the previous one stops working. */
  rotateKoboLink: () => http.post<KoboLinkResponse>('/uploads/kobo-link/rotate'),
};
