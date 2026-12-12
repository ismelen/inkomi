import { create } from 'zustand';
import { UploadTree } from '../models/upload-tree';
import { getTrees, listHistory, listQueue, onActivityChange } from '../services/activity-db';
import { loadOlderHistory } from '../services/sync-service';

const historyPage = 30;

interface ActivityState {
  queue: UploadTree[];
  /** Uploads that left the queue while the app was open, until dismissed; newest first. */
  recentDone: UploadTree[];
  history: UploadTree[];
  historyEnd: boolean;
  loadingMore: boolean;
  reload(): Promise<void>;
  dismissDone(rootId: string): void;
  clearDone(): void;
  loadMoreHistory(): Promise<void>;
}

let reloadScheduled = false;

export const useActivity = create<ActivityState>()((set, get) => ({
  queue: [],
  recentDone: [],
  history: [],
  historyEnd: false,
  loadingMore: false,

  reload: async () => {
    const limit = Math.max(historyPage, get().history.length);
    const before = get();
    const [queue, history] = await Promise.all([listQueue(), listHistory(limit)]);
    const queued = new Set(queue.map((t) => t.root.id));
    const left = before.queue.map((t) => t.root.id).filter((id) => !queued.has(id));
    const shown = before.recentDone.map((t) => t.root.id).filter((id) => !queued.has(id));
    const recentDone = await getTrees([...new Set([...left, ...shown])]);
    // a dismissal made while the trees were loading wins
    const dismissed = new Set(
      shown.filter((id) => !get().recentDone.some((t) => t.root.id === id))
    );
    set({ queue, history, recentDone: recentDone.filter((t) => !dismissed.has(t.root.id)) });
  },

  dismissDone: (rootId) =>
    set({ recentDone: get().recentDone.filter((t) => t.root.id !== rootId) }),

  clearDone: () => set({ recentDone: [] }),

  /** Next local page; when the local history runs out, the next page from the server. */
  loadMoreHistory: async () => {
    const { history, loadingMore, historyEnd } = get();
    if (loadingMore || historyEnd) return;
    set({ loadingMore: true });
    try {
      const last = history[history.length - 1]?.root;
      const before = last ? { createdAt: last.createdAt, id: last.id } : undefined;
      let page = await listHistory(historyPage, before);
      if (page.length < historyPage) {
        const more = await loadOlderHistory();
        page = await listHistory(historyPage, before);
        if (!more && page.length < historyPage) set({ historyEnd: true });
      }
      const known = new Set(get().history.map((t) => t.root.id));
      set({ history: [...get().history, ...page.filter((t) => !known.has(t.root.id))] });
    } catch (err) {
      console.warn('load history', err);
    } finally {
      set({ loadingMore: false });
    }
  },
}));

// Database changes come in bursts (one per event): reload once per tick.
onActivityChange(() => {
  if (reloadScheduled) return;
  reloadScheduled = true;
  setTimeout(() => {
    reloadScheduled = false;
    void useActivity.getState().reload();
  }, 50);
});
