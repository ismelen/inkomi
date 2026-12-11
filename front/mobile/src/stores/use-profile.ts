import { create } from 'zustand';
import { usersApi } from '../api/users-api';
import { ProfileResponse } from '../api/types/users';

interface ProfileState {
  profile?: ProfileResponse;
  loading: boolean;
  load(): Promise<void>;
  reset(): void;
}

export const useProfile = create<ProfileState>()((set) => ({
  loading: false,

  load: async () => {
    set({ loading: true });
    try {
      set({ profile: await usersApi.me() });
    } finally {
      set({ loading: false });
    }
  },

  reset: () => set({ profile: undefined, loading: false }),
}));
