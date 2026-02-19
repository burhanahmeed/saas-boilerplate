'use client';

import { useAuthStore } from '@/store/useAuthStore';
import { useRouter } from 'next/navigation';
import { useEffect } from 'react';
import Link from 'next/link';
import { useWorkspaceStore } from '@/store/useWorkspaceStore';
import { signOut } from '@/lib/auth';
import { useQuery } from '@tanstack/react-query';
import { userApi, teamApi } from '@/lib/api';

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const { user, setUser, clearAuth } = useAuthStore();
  const { setWorkspaces } = useWorkspaceStore();
  const router = useRouter();

  // Fetch current user on mount
  const { data: currentUser, isLoading } = useQuery({
    queryKey: ['user-me'],
    queryFn: userApi.getMe,
    retry: false,
    onSuccess: (data) => {
      setUser(data);
    },
    onError: () => {
      clearAuth();
      router.push('/auth/login');
    },
  });

  // Fetch teams
  const { data: teams } = useQuery({
    queryKey: ['teams'],
    queryFn: teamApi.list,
    onSuccess: (data) => {
      setWorkspaces(data);
    },
  });

  const handleLogout = async () => {
    await signOut();
    clearAuth();
    router.push('/auth/login');
  };

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-gray-600">Loading...</div>
      </div>
    );
  }

  if (!currentUser) {
    return null;
  }

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white border-b border-gray-200">
        <div className="container mx-auto px-4 py-3 flex items-center justify-between">
          <Link href="/dashboard" className="text-xl font-bold text-gray-900">
            SaaS Boilerplate
          </Link>

          <div className="flex items-center gap-4">
            <div className="flex items-center gap-2">
              {user?.image && (
                <img
                  src={user.image}
                  alt={user.name}
                  className="w-8 h-8 rounded-full"
                />
              )}
              <span className="text-sm text-gray-600">{user?.name}</span>
              <button
                onClick={handleLogout}
                className="text-sm text-gray-600 hover:text-gray-900"
              >
                Logout
              </button>
            </div>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main>{children}</main>
    </div>
  );
}
