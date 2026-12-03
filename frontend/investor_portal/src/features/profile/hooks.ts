"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { authKeys } from "@filmxfund/shared/features/auth/hooks";
import type { Me } from "@filmxfund/shared/features/auth/types";

import { profileApi } from "./api";
import type {
  CreateCreatorRequest,
  Profile,
  SocialProfileRequest,
  UpdateUserRequest,
  WorkLinkRequest,
} from "./types";

export const profileKeys = {
  profile: ["profile"] as const,
  username: (username: string) => ["profile", "username", username] as const,
};

/** The signed-in user's profile, starting from what the server rendered. */
export function useProfile(initialProfile: Profile) {
  return useQuery({
    queryKey: profileKeys.profile,
    queryFn: profileApi.profile,
    initialData: initialProfile,
  });
}

/** Whether a (valid, normalized) username is free. Disabled for an empty value. */
export function useUsernameAvailability(username: string) {
  return useQuery({
    queryKey: profileKeys.username(username),
    queryFn: () => profileApi.usernameAvailability(username),
    enabled: username !== "",
    staleTime: Infinity,
  });
}

/** Refetches /me and the profile after anything on the profile changes. */
function useRefreshProfile() {
  const queryClient = useQueryClient();
  return () => {
    void queryClient.invalidateQueries({ queryKey: profileKeys.profile });
    void queryClient.invalidateQueries({ queryKey: authKeys.me });
  };
}

export function useUpdateUser() {
  const queryClient = useQueryClient();
  const refreshProfile = useRefreshProfile();
  return useMutation({
    mutationFn: (body: UpdateUserRequest) => profileApi.updateUser(body),
    onSuccess: (me: Me) => {
      queryClient.setQueryData(authKeys.me, me);
      refreshProfile();
    },
  });
}

export function useUploadPhoto() {
  const refreshProfile = useRefreshProfile();
  return useMutation({ mutationFn: profileApi.uploadPhoto, onSuccess: refreshProfile });
}

export function useCreateCreator() {
  const refreshProfile = useRefreshProfile();
  return useMutation({
    mutationFn: (body: CreateCreatorRequest) => profileApi.createCreator(body),
    onSuccess: refreshProfile,
  });
}

export function useUpdateCategories() {
  const refreshProfile = useRefreshProfile();
  return useMutation({
    mutationFn: (categories: string[]) => profileApi.updateCreator({ categories }),
    onSuccess: refreshProfile,
  });
}

export function useAddSocialProfile() {
  const refreshProfile = useRefreshProfile();
  return useMutation({
    mutationFn: (body: SocialProfileRequest) => profileApi.addSocialProfile(body),
    onSuccess: refreshProfile,
  });
}

export function useUpdateSocialProfile() {
  const refreshProfile = useRefreshProfile();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: SocialProfileRequest }) =>
      profileApi.updateSocialProfile(id, body),
    onSuccess: refreshProfile,
  });
}

export function useRemoveSocialProfile() {
  const refreshProfile = useRefreshProfile();
  return useMutation({ mutationFn: profileApi.removeSocialProfile, onSuccess: refreshProfile });
}

export function useAddWorkLink() {
  const refreshProfile = useRefreshProfile();
  return useMutation({
    mutationFn: (body: WorkLinkRequest) => profileApi.addWorkLink(body),
    onSuccess: refreshProfile,
  });
}

export function useUpdateWorkLink() {
  const refreshProfile = useRefreshProfile();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: WorkLinkRequest }) =>
      profileApi.updateWorkLink(id, body),
    onSuccess: refreshProfile,
  });
}

export function useRemoveWorkLink() {
  const refreshProfile = useRefreshProfile();
  return useMutation({ mutationFn: profileApi.removeWorkLink, onSuccess: refreshProfile });
}
