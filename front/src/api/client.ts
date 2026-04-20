import axios from 'axios';

const API_BASE_URL = '/api/v1';

export const apiClient = axios.create({
  baseURL: API_BASE_URL,
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json',
  },
});

// Request interceptor
apiClient.interceptors.request.use(
  (config) => {
    // Add auth token if needed
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

// Cookie management APIs
export interface CookieInfo {
  platform: string;
  file: string;
  path: string;
  exists: boolean;
  size?: number;
  modified_at?: string;
}

export interface ListCookiesResponse {
  cookies: CookieInfo[];
}

export const listCookies = () =>
  apiClient.get<ListCookiesResponse>('/cookies');

export const deleteCookie = (platform: string) =>
  apiClient.delete(`/cookies/${platform}`);

export const validateCookie = (platform: string) =>
  apiClient.post<{ valid: boolean; error?: string }>('/cookies/validate', { platform });

export const uploadCookie = (
  platform: string,
  cookieText: string
) => {
  const formData = new FormData();
  formData.append('platform', platform);
  formData.append('cookie_text', cookieText);
  return apiClient.post('/videos/cookie', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
};

export const uploadCookieFile = (
  platform: string,
  file: File
) => {
  const formData = new FormData();
  formData.append('platform', platform);
  formData.append('cookie', file);
  return apiClient.post('/videos/cookie', formData, {
    headers: { 'Content-Type': 'multipart/form-data' },
  });
};
