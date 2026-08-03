import { createFileRoute } from '@tanstack/react-router';
import { SchedulesView } from '@/features/schedules/views/schedules-view';

export const Route = createFileRoute('/_dashboard/schedules')({
  component: SchedulesView,
});
