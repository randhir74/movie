export interface Craft {
  slug: string;
  name: string;
}

export interface PostAuthor {
  user_id: string;
  username: string;
  name: string;
  photo_url: string;
  is_verified: boolean;
  open_to_opportunities: boolean;
}

export interface PostMediaItem {
  position: number;
  media_type: string;
  media_url: string;
  thumbnail_url: string;
  duration_seconds: number | null;
  alt_text: string;
  processing_status: string;
}

export interface Post {
  id: string;
  media_type: string;
  media_url: string;
  thumbnail_url: string;
  duration_seconds: number | null;
  media_count: number;
  media: PostMediaItem[];
  caption: string;
  crafts: Craft[];
  tags: string[];
  processing_status: string;
  publication_status: string;
  published_at: string | null;
  created_at: string;
  author: PostAuthor;
}

export interface Category {
  slug: string;
  name: string;
}
