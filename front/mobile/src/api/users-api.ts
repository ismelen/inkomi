import { http } from './http-client';
import { ProfileResponse } from './types/users';

export const usersApi = {
  me: () => http.get<ProfileResponse>('/users/me'),
  /** An empty token stops the push notifications of the user. */
  setFcmToken: (token: string) => http.put<void>('/users/me/fcm-token', { token }),
};
