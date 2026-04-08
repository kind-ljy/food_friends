// API 类型定义
export interface User {
  id: number;
  username: string;
  nickname: string;
  avatar: string;
  bio: string;
  created_at: string;
}

export interface UserPublic {
  id: number;
  nickname: string;
  avatar: string;
  bio: string;
}

export interface FoodPreference {
  id: number;
  user_id: number;
  cuisine_types: string[];
  spicy_level: number;
  dietary_restrictions: string[];
  budget_min: number;
  budget_max: number;
}

export interface Post {
  id: number;
  author_id: number;
  author?: User;
  title: string;
  description: string;
  cuisine_type: string;
  location_name: string;
  latitude: number;
  longitude: number;
  dining_time: string;
  max_people: number;
  current_people: number;
  status: 'open' | 'full' | 'closed' | 'expired';
  created_at: string;
  updated_at: string;
  match_score?: number;
}

export interface PostParticipant {
  id: number;
  post_id: number;
  user_id: number;
  user?: User;
  status: 'pending' | 'accepted' | 'rejected';
  joined_at: string;
}

export interface ApiResponse<T> {
  code: number;
  message: string;
  data?: T;
}

export interface LoginResponse {
  token: string;
  user: User;
}

export interface PostListResponse {
  posts: Post[];
  total: number;
  page: number;
}

// 菜系列表
export const CUISINE_TYPES = [
  '川菜', '粤菜', '湘菜', '鲁菜', '苏菜', '浙菜', '闽菜', '徽菜',
  '日料', '韩料', '西餐', '东南亚', '火锅', '烧烤', '小吃', '素食',
  '海鲜', '自助', '咖啡简餐', '其他',
];

// 辣度等级
export const SPICY_LEVELS = [
  {label: '不吃辣', value: 0},
  {label: '微辣', value: 1},
  {label: '中辣', value: 2},
  {label: '重辣', value: 3},
  {label: '变态辣', value: 4},
];

// 饮食限制
export const DIETARY_RESTRICTIONS = [
  '无', '素食', '清真', '无麸质', '低碳水', '无乳制品', '坚果过敏',
];

// Phase 2 类型

export interface Conversation {
  id: number;
  type: 'group' | 'private';
  post_id: number;
  created_at: string;
}

export interface Message {
  id: number;
  conversation_id: number;
  sender_id: number;
  sender?: User;
  content: string;
  type: 'text' | 'image';
  created_at: string;
}

export interface Review {
  id: number;
  post_id: number;
  reviewer_id: number;
  reviewer?: User;
  reviewee_id: number;
  reviewee?: User;
  punctuality: number;
  personality: number;
  compatibility: number;
  comment: string;
  created_at: string;
}

export interface CheckIn {
  id: number;
  user_id: number;
  post_id: number;
  restaurant_name: string;
  cuisine_type: string;
  location_name: string;
  latitude: number;
  longitude: number;
  photo_url: string;
  note: string;
  rating: number;
  created_at: string;
}

export interface UserLevel {
  id: number;
  user_id: number;
  total_dinings: number;
  total_check_ins: number;
  total_reviews: number;
  avg_punctuality: number;
  avg_personality: number;
  avg_compatibility: number;
  level: number;
  experience: number;
}

export interface UserLevelResponse {
  level: UserLevel;
  level_name: string;
  next_exp: number;
}

export interface Restaurant {
  id: number;
  name: string;
  cuisine_type: string;
  address: string;
  latitude: number;
  longitude: number;
  phone: string;
  avg_price: number;
  rating: number;
  total_ratings: number;
  photo_url: string;
}

export interface NearbyRestaurantResult {
  restaurant: Restaurant;
  distance_km: number;
}

export interface UserRecommendation {
  user: UserPublic;
  score: number;
  reason: string;
  level?: UserLevel;
  preference?: FoodPreference;
}
