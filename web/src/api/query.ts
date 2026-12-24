import { QueryClient, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  ApiError,
  NetworkError,
  api,
  isAbortError,
  type CreateInvitationInput,
  type MeetingCreateInput,
  type UpdateInvitationInput,
} from "./client";

const ownerRoot = ["owner"] as const;
const publicRoot = ["public"] as const;
const availabilityRoot = [...publicRoot, "availability"] as const;

export const queryKeys = {
  dashboard: [...ownerRoot, "dashboard"] as const,
  upcomingMeetings: [...ownerRoot, "upcoming-meetings"] as const,
  calendar: (month: string | undefined) => [...ownerRoot, "calendar", month] as const,
  invitations: [...ownerRoot, "invitations"] as const,
  invitation: (invitationId: string) => [...ownerRoot, "invitations", invitationId] as const,
  invitationHistory: (invitationId: string) =>
    [...ownerRoot, "invitations", invitationId, "meetings"] as const,
  publicInvitation: (token: string) => [...publicRoot, "invitations", token] as const,
  availability: (token: string, date: string, durationMinutes: number) =>
    [...availabilityRoot, token, date, durationMinutes] as const,
};

export function shouldRetryQuery(failureCount: number, error: unknown): boolean {
  if (failureCount >= 1 || isAbortError(error)) {
    return false;
  }
  if (error instanceof NetworkError) {
    return true;
  }
  return error instanceof ApiError && error.status >= 500;
}

export function createQueryClient(options: { retryDelay?: number } = {}): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 0,
        retry: shouldRetryQuery,
        ...(options.retryDelay === undefined ? {} : { retryDelay: options.retryDelay }),
      },
      mutations: {
        // Explicit submissions fail immediately instead of running on reconnect.
        networkMode: "always",
        retry: false,
      },
    },
  });
}

export function useInvitations() {
  return useQuery({
    queryKey: queryKeys.invitations,
    queryFn: ({ signal }) => api.listInvitations({ signal }),
  });
}

export function useDashboard() {
  return useQuery({
    queryKey: queryKeys.dashboard,
    queryFn: ({ signal }) => api.getDashboard({ signal }),
  });
}

export function useUpcomingMeetings() {
  return useQuery({
    queryKey: queryKeys.upcomingMeetings,
    queryFn: ({ signal }) => api.getUpcomingMeetings({ signal }),
  });
}

export function useCalendar(month?: string) {
  return useQuery({
    queryKey: queryKeys.calendar(month),
    queryFn: ({ signal }) => api.getCalendar(month, { signal }),
  });
}

export function useInvitation(invitationId: string) {
  return useQuery({
    queryKey: queryKeys.invitation(invitationId),
    queryFn: ({ signal }) => api.getInvitation(invitationId, { signal }),
  });
}

export function useInvitationHistory(invitationId: string) {
  return useQuery({
    queryKey: queryKeys.invitationHistory(invitationId),
    queryFn: ({ signal }) => api.getInvitationHistory(invitationId, { signal }),
  });
}

export function usePublicInvitation(token: string) {
  return useQuery({
    queryKey: queryKeys.publicInvitation(token),
    queryFn: ({ signal }) => api.getPublicInvitation(token, { signal }),
  });
}

export function useAvailability(
  token: string,
  date: string | undefined,
  durationMinutes: number | undefined,
) {
  const selectedDate = date ?? "";
  const selectedDuration = durationMinutes ?? 0;
  return useQuery({
    queryKey: queryKeys.availability(token, selectedDate, selectedDuration),
    queryFn: ({ signal }) =>
      api.getPublicAvailability(token, selectedDate, selectedDuration, { signal }),
    enabled: Boolean(token && date && durationMinutes),
  });
}

export function useCreateInvitation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: CreateInvitationInput) => api.createInvitation(input),
    onSuccess: (created) => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.invitations });
      void queryClient.invalidateQueries({ queryKey: queryKeys.invitation(created.id) });
    },
  });
}

export function useUpdateInvitation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ invitationId, input }: { invitationId: string; input: UpdateInvitationInput }) =>
      api.updateInvitation(invitationId, input),
    onSuccess: (updated, { invitationId }) => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.invitations });
      void queryClient.invalidateQueries({ queryKey: queryKeys.invitation(invitationId) });
      void queryClient.invalidateQueries({ queryKey: publicRoot });
    },
  });
}

export function useRevokeInvitation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (invitationId: string) => api.revokeInvitation(invitationId),
    onSuccess: (_revoked, invitationId) => {
      void queryClient.invalidateQueries({ queryKey: queryKeys.invitations });
      void queryClient.invalidateQueries({ queryKey: queryKeys.invitation(invitationId) });
      // Revocation removes the cached active public state entirely so no
      // stale active metadata or availability survives the write.
      void queryClient.removeQueries({ queryKey: publicRoot });
    },
  });
}

export function useCreateMeeting(token: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (input: MeetingCreateInput) => api.createMeeting(token, input),
    gcTime: 0,
    onError: (error) => {
      if (error instanceof ApiError && (error.status === 404 || error.status === 410)) {
        queryClient.removeQueries({ queryKey: queryKeys.publicInvitation(token) });
        queryClient.removeQueries({ queryKey: [...availabilityRoot, token] });
      }
    },
    onSuccess: async () => {
      // TanStack Query reuses a pending first fetch when invalidating a key
      // with no cached data. Cancel pre-booking reads before refetching.
      await Promise.all([
        queryClient.cancelQueries({ queryKey: availabilityRoot }),
        queryClient.cancelQueries({ queryKey: ownerRoot }),
      ]);
      void queryClient.invalidateQueries({ queryKey: availabilityRoot });
      void queryClient.invalidateQueries({ queryKey: ownerRoot });
    },
  });
}
