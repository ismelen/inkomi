// Mirror of back/auth-service/internal/infra/api/dtos (camelCase).

export type Provider = 'google';

export interface ProfileResponse {
  id: number;
  email?: string;
  emailVerified: boolean;
  hasPassword: boolean;
  providers: Provider[];
}

export interface FCMTokenRequest {
  token: string;
}
