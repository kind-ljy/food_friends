import api from './client';
import {
  ApiResponse,
  LoginResponse,
  User,
  FoodPreference,
  Post,
  PostParticipant,
  PostListResponse,
  Conversation,
  Message,
  Review,
  CheckIn,
  UserLevelResponse,
  NearbyRestaurantResult,
  Restaurant,
  UserRecommendation,
} from '../types';

// ========== Auth ==========
export const register = (username: string, password: string, nickname?: string) =>
  api.post<any, ApiResponse<{id: number; username: string}>>('/auth/register', {
    username,
    password,
    nickname,
  });

export const login = (username: string, password: string) =>
  api.post<any, ApiResponse<LoginResponse>>('/auth/login', {username, password});

// ========== User ==========
export const getMe = () => api.get<any, ApiResponse<User>>('/users/me');

export const updateMe = (data: {nickname?: string; avatar?: string; bio?: string}) =>
  api.put<any, ApiResponse<User>>('/users/me', data);

export const getUser = (id: number) =>
  api.get<any, ApiResponse<User>>(`/users/${id}`);

// ========== Preferences ==========
export const getPreferences = () =>
  api.get<any, ApiResponse<FoodPreference>>('/users/me/preferences');

export const updatePreferences = (data: {
  cuisine_types: string[];
  spicy_level: number;
  dietary_restrictions: string[];
  budget_min: number;
  budget_max: number;
}) => api.put<any, ApiResponse<FoodPreference>>('/users/me/preferences', data);

// ========== Posts ==========
export const createPost = (data: {
  title: string;
  description?: string;
  cuisine_type: string;
  location_name?: string;
  dining_time: string;
  max_people: number;
}) => api.post<any, ApiResponse<Post>>('/posts', data);

export const listPosts = (params?: {
  page?: number;
  page_size?: number;
  cuisine_type?: string;
  sort?: string;
}) => api.get<any, ApiResponse<PostListResponse>>('/posts', {params});

export const getPost = (id: number) =>
  api.get<any, ApiResponse<{post: Post; participants: PostParticipant[]}>>(`/posts/${id}`);

export const updatePost = (id: number, data: {title?: string; description?: string; status?: string}) =>
  api.put<any, ApiResponse<Post>>(`/posts/${id}`, data);

export const deletePost = (id: number) =>
  api.delete<any, ApiResponse<null>>(`/posts/${id}`);

export const getMyPosts = () => api.get<any, ApiResponse<Post[]>>('/posts/mine');

export const getJoinedPosts = () => api.get<any, ApiResponse<Post[]>>('/posts/joined');

export const joinPost = (id: number) =>
  api.post<any, ApiResponse<{message: string}>>(`/posts/${id}/join`);

export const handleParticipant = (postId: number, userId: number, accept: boolean) =>
  api.put<any, ApiResponse<null>>(`/posts/${postId}/participants/${userId}`, {accept});

// ========== Chat ==========
export const getConversations = () =>
  api.get<any, ApiResponse<Conversation[]>>('/conversations');

export const createPrivateChat = (targetUserId: number) =>
  api.post<any, ApiResponse<Conversation>>('/conversations/private', {target_user_id: targetUserId});

export const getMessages = (convId: number, page = 1) =>
  api.get<any, ApiResponse<Message[]>>(`/conversations/${convId}/messages`, {params: {page}});

export const sendMessage = (convId: number, content: string, type = 'text') =>
  api.post<any, ApiResponse<Message>>(`/conversations/${convId}/messages`, {content, type});

// ========== Reviews ==========
export const createReview = (data: {
  post_id: number; reviewee_id: number;
  punctuality: number; personality: number; compatibility: number; comment?: string;
}) => api.post<any, ApiResponse<Review>>('/reviews', data);

export const getUserReviews = (userId: number) =>
  api.get<any, ApiResponse<Review[]>>(`/users/${userId}/reviews`);

export const getPostReviews = (postId: number) =>
  api.get<any, ApiResponse<Review[]>>(`/posts/${postId}/reviews`);

// ========== CheckIns ==========
export const createCheckIn = (data: {
  restaurant_name: string; cuisine_type?: string; location_name?: string;
  latitude?: number; longitude?: number; photo_url?: string; note?: string; rating: number; post_id?: number;
}) => api.post<any, ApiResponse<CheckIn>>('/checkins', data);

export const getMyCheckIns = () =>
  api.get<any, ApiResponse<CheckIn[]>>('/users/me/checkins');

export const getUserCheckIns = (userId: number) =>
  api.get<any, ApiResponse<CheckIn[]>>(`/users/${userId}/checkins`);

// ========== Level ==========
export const getMyLevel = () =>
  api.get<any, ApiResponse<UserLevelResponse>>('/users/me/level');

export const getUserLevel = (userId: number) =>
  api.get<any, ApiResponse<UserLevelResponse>>(`/users/${userId}/level`);

// ========== Recommend ==========
export const getDailyRecommendations = (limit = 10) =>
  api.get<any, ApiResponse<UserRecommendation[]>>('/recommend/daily', {params: {limit}});

export const handleRecommendation = (recId: number, status: 'liked' | 'passed') =>
  api.put<any, ApiResponse<null>>(`/recommend/${recId}`, {status});

// ========== Restaurants ==========
export const getNearbyRestaurants = (lat: number, lng: number, radius = 5, cuisineType?: string) =>
  api.get<any, ApiResponse<NearbyRestaurantResult[]>>('/restaurants/nearby', {
    params: {lat, lng, radius, cuisine_type: cuisineType},
  });

export const getRestaurant = (id: number) =>
  api.get<any, ApiResponse<Restaurant>>(`/restaurants/${id}`);

export const getRestaurantsByCuisine = (cuisine: string, limit = 20) =>
  api.get<any, ApiResponse<Restaurant[]>>(`/restaurants/cuisine/${cuisine}`, {params: {limit}});
