/**
 * Mirrors backend/internal/user/dto/user_dto.go and creator_dto.go — keep in sync.
 */
import type { CreatorStatus } from "@filmxfund/shared/features/auth/types";

export type SocialPlatform = "INSTAGRAM" | "YOUTUBE" | "FACEBOOK" | "X" | "LINKEDIN" | "OTHER";

// --- Requests ---

export interface UpdateUserRequest {
  first_name: string;
  last_name: string;
  username: string;
  bio: string;
}

export interface SocialProfileRequest {
  platform: SocialPlatform;
  url: string;
}

export interface WorkLinkRequest {
  url: string;
  title: string;
}

export interface CreateCreatorRequest {
  /** Category slugs. */
  categories: string[];
  social_profiles: SocialProfileRequest[];
  work_links: WorkLinkRequest[];
}

export interface UpdateCreatorRequest {
  categories: string[];
}

// --- Responses ---

export interface Category {
  slug: string;
  name: string;
}

export interface SocialProfile {
  id: string;
  platform: SocialPlatform;
  url: string;
  position: number;
}

export interface WorkLink {
  id: string;
  url: string;
  /** Empty when the creator didn't add one. */
  title: string;
  /** Empty unless the link is a YouTube video. */
  thumbnail_url: string;
  position: number;
}

export interface Creator {
  status: CreatorStatus;
  /** The platform team's reason when an application is rejected or returned. */
  review_note: string;
  submitted_at: string;
  reviewed_at: string | null;
  categories: Category[];
  social_profiles: SocialProfile[];
  work_links: WorkLink[];
}

export interface Profile {
  user_id: string;
  username: string;
  first_name: string;
  last_name: string;
  bio: string;
  photo_url: string;
  created_at: string;
  /** Null until the user applies as a creator. */
  creator: Creator | null;
}

export interface UsernameAvailability {
  available: boolean;
}

export interface PhotoUploadResponse {
  photo_url: string;
}
