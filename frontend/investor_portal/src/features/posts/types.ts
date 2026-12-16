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

export interface Post {
  id: string;
  media_type: string;
  media_url: string;
  thumbnail_url: string;
  duration_seconds: number | null;
  caption: string;
  crafts: Craft[];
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
