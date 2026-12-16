import type { Me } from "@filmxfund/shared/features/auth/types";
import { apiFetch, apiUpload } from "@filmxfund/shared/lib/api/client";

import { PHOTO_FORM_FIELD } from "./constants";
import type {
  Category,
  CreateCreatorRequest,
  Creator,
  PhotoUploadResponse,
  Profile,
  SocialProfile,
  SocialProfileRequest,
  UpdateCreatorRequest,
  UpdateUserRequest,
  UsernameAvailability,
  WorkLink,
  WorkLinkRequest,
} from "./types";

/** Browser calls for profiles and creator applications (backend cmd/api/main.go). */
export const profileApi = {
  profile: () => apiFetch<Profile>("/users/me/profile"),

  categories: () => apiFetch<Category[]>("/categories"),

  /** Step 1 of profile setup and edit profile. Responds with the updated /me. */
  updateUser: (body: UpdateUserRequest) => apiFetch<Me>("/users/me", { method: "PUT", body }),

  usernameAvailability: (username: string) =>
    apiFetch<UsernameAvailability>(
      `/users/username-availability?${new URLSearchParams({ username })}`,
    ),

  uploadPhoto: (photo: File) => {
    const formData = new FormData();
    formData.append(PHOTO_FORM_FIELD, photo);
    return apiUpload<PhotoUploadResponse>("/users/me/photo", formData);
  },

  /** "Submit for review": categories and links together. */
  createCreator: (body: CreateCreatorRequest) =>
    apiFetch<Creator>("/creators", { method: "POST", body }),

  updateCreator: (body: UpdateCreatorRequest) =>
    apiFetch<Creator>("/creators/me", { method: "PUT", body }),

  addSocialProfile: (body: SocialProfileRequest) =>
    apiFetch<SocialProfile>("/creators/me/social-profiles", { method: "POST", body }),

  updateSocialProfile: (id: string, body: SocialProfileRequest) =>
    apiFetch<SocialProfile>(`/creators/me/social-profiles/${id}`, { method: "PUT", body }),

  removeSocialProfile: (id: string) =>
    apiFetch<void>(`/creators/me/social-profiles/${id}`, { method: "DELETE" }),

  addWorkLink: (body: WorkLinkRequest) =>
    apiFetch<WorkLink>("/creators/me/work-links", { method: "POST", body }),

  updateWorkLink: (id: string, body: WorkLinkRequest) =>
    apiFetch<WorkLink>(`/creators/me/work-links/${id}`, { method: "PUT", body }),

  removeWorkLink: (id: string) =>
    apiFetch<void>(`/creators/me/work-links/${id}`, { method: "DELETE" }),
};
