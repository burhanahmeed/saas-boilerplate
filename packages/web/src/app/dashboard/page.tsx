'use client';

import { useQuery } from '@tanstack/react-query';
import { teamApi, userApi } from '@/lib/api';
import { useAuthStore } from '@/store/useAuthStore';
import { useWorkspaceStore } from '@/store/useWorkspaceStore';
import Link from 'next/link';

export default function DashboardPage() {
  const { user } = useAuthStore();
  const { workspaces, setWorkspaces } = useWorkspaceStore();

  const { data: teams } = useQuery({
    queryKey: ['teams'],
    queryFn: teamApi.list,
    onSuccess: (data) => {
      setWorkspaces(data);
    },
  });

  return (
    <div className="container mx-auto px-4 py-8">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-gray-900">Welcome back, {user?.name}!</h1>
        <p className="text-gray-600 mt-2">Manage your workspaces and settings.</p>
      </div>

      {/* Quick Stats */}
      <div className="grid md:grid-cols-3 gap-6 mb-8">
        <div className="bg-white rounded-lg shadow-sm p-6 border border-gray-200">
          <h3 className="text-sm font-medium text-gray-500 mb-2">Total Workspaces</h3>
          <p className="text-3xl font-bold text-gray-900">{workspaces.length}</p>
        </div>
        <div className="bg-white rounded-lg shadow-sm p-6 border border-gray-200">
          <h3 className="text-sm font-medium text-gray-500 mb-2">Active Workspace</h3>
          <p className="text-lg font-semibold text-gray-900">
            {workspaces.length > 0 ? workspaces[0].name : 'None'}
          </p>
        </div>
        <div className="bg-white rounded-lg shadow-sm p-6 border border-gray-200">
          <h3 className="text-sm font-medium text-gray-500 mb-2">Account Status</h3>
          <p className="text-lg font-semibold text-green-600">Active</p>
        </div>
      </div>

      {/* Workspaces */}
      <div className="bg-white rounded-lg shadow-sm border border-gray-200">
        <div className="p-6 border-b border-gray-200 flex items-center justify-between">
          <h2 className="text-xl font-semibold text-gray-900">Your Workspaces</h2>
          <Link
            href="/dashboard/workspaces/new"
            className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors text-sm"
          >
            New Workspace
          </Link>
        </div>
        <div className="p-6">
          {workspaces.length === 0 ? (
            <div className="text-center py-12">
              <p className="text-gray-600 mb-4">You don&apos;t have any workspaces yet.</p>
              <Link
                href="/dashboard/workspaces/new"
                className="px-6 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors inline-block"
              >
                Create Your First Workspace
              </Link>
            </div>
          ) : (
            <div className="grid md:grid-cols-2 lg:grid-cols-3 gap-4">
              {workspaces.map((workspace) => (
                <Link
                  key={workspace.id}
                  href={`/dashboard/workspaces/${workspace.id}`}
                  className="block p-4 border border-gray-200 rounded-lg hover:border-blue-500 hover:bg-gray-50 transition-colors"
                >
                  <h3 className="font-semibold text-gray-900">{workspace.name}</h3>
                  <p className="text-sm text-gray-600 mt-1">/{workspace.slug}</p>
                  <span className="inline-block mt-2 px-2 py-1 bg-gray-100 text-gray-700 text-xs rounded capitalize">
                    {workspace.role}
                  </span>
                </Link>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
