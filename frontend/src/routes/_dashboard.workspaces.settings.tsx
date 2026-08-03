import { createFileRoute } from '@tanstack/react-router';
import { WorkspaceSettingsView } from '@/features/workspaces/views/workspace-settings-view';

export const Route = createFileRoute('/_dashboard/workspaces/settings')({
  component: WorkspaceSettingsView,
});
