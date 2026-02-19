import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { Team } from '@/types';

interface WorkspaceState {
  currentWorkspace: Team | null;
  workspaces: Team[];
  setCurrentWorkspace: (workspace: Team) => void;
  setWorkspaces: (workspaces: Team[]) => void;
  addWorkspace: (workspace: Team) => void;
  updateWorkspace: (id: string, data: Partial<Team>) => void;
  removeWorkspace: (id: string) => void;
}

export const useWorkspaceStore = create<WorkspaceState>()(
  persist(
    (set) => ({
      currentWorkspace: null,
      workspaces: [],
      setCurrentWorkspace: (workspace) => set({ currentWorkspace: workspace }),
      setWorkspaces: (workspaces) => set({ workspaces }),
      addWorkspace: (workspace) =>
        set((state) => ({ workspaces: [...state.workspaces, workspace] })),
      updateWorkspace: (id, data) =>
        set((state) => ({
          workspaces: state.workspaces.map((w) => (w.id === id ? { ...w, ...data } : w)),
          currentWorkspace:
            state.currentWorkspace?.id === id
              ? { ...state.currentWorkspace, ...data }
              : state.currentWorkspace,
        })),
      removeWorkspace: (id) =>
        set((state) => ({
          workspaces: state.workspaces.filter((w) => w.id !== id),
          currentWorkspace:
            state.currentWorkspace?.id === id ? null : state.currentWorkspace,
        })),
    }),
    {
      name: 'workspace-storage',
    }
  )
);
