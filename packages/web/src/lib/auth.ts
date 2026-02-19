import { createAuthClient } from 'better-auth/react';

const authUrl = process.env.NEXT_PUBLIC_BETTER_AUTH_URL || 'http://localhost:3000/api/auth';

export const auth = createAuthClient({
  baseURL: authUrl,
});

export const { signIn, signOut, signUp, useSession } = auth;
