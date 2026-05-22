const BASE_URL = 'http://localhost:8000'

function getToken(): string {
  return uni.getStorageSync('token') || ''
}

interface RequestOptions {
  url: string
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  data?: Record<string, any>
}

export interface ApiResponse<T = any> {
  code?: number
  message?: string
  data?: T
}

export interface OrderItem {
  id: number
  merchant_id?: number
  title: string
  description?: string
  category: string
  city: string
  location?: string
  budget: number
  deadline?: string
  requirements?: string
  status: string
  created_at?: string
  merchant_name?: string
  application_count?: number
  applications_count?: number
  merchant?: Record<string, any>
}

export interface OrderApplicationItem {
  id: number
  order_id: number
  blogger_id?: number
  status: string
  note_url?: string
  message?: string
  created_at?: string
  blogger?: Record<string, any>
  blogger_profile?: Record<string, any>
}

export function request<T = any>(options: RequestOptions): Promise<T> {
  return new Promise((resolve, reject) => {
    uni.request({
      url: BASE_URL + options.url,
      method: options.method || 'GET',
      data: options.data,
      header: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${getToken()}`,
      },
      success: (res: any) => {
        if (res.statusCode === 401) {
          uni.navigateTo({ url: '/pages/login/index' })
          reject(new Error('未授权'))
          return
        }
        resolve(res.data as T)
      },
      fail: (err: any) => reject(err),
    })
  })
}

export const api = {
  login: (data: { code: string; phone?: string; role?: string }) => request<ApiResponse<{ token?: string }>>({ url: '/api/v1/auth/login', method: 'POST', data }),
  getBloggerProfile: () => request<ApiResponse<Record<string, any>>>({ url: '/api/v1/blogger/profile' }),
  submitVerification: (data: {
    real_name: string
    id_card: string
    id_card_front: string
    id_card_back: string
  }) => request<ApiResponse>({ url: '/api/v1/blogger/verify', method: 'POST', data }),
  updateBloggerInfo: (data: {
    platform: string
    social_url: string
    bio?: string
    tags?: string
    city: string
    followers_count: number
  }) => request<ApiResponse>({ url: '/api/v1/blogger/info', method: 'PUT', data }),
  getUserProfile: () => request<ApiResponse<Record<string, any>>>({ url: '/api/v1/user/profile' }),
  updateUserProfile: (data: { nickname?: string; avatar?: string }) => request<ApiResponse>({ url: '/api/v1/user/profile', method: 'PUT', data }),

  listOrders: (params?: { city?: string; category?: string; min_budget?: number; max_budget?: number; page?: number; page_size?: number }) =>
    request<ApiResponse<OrderItem[] | { list?: OrderItem[]; items?: OrderItem[]; total?: number }>>({ url: '/api/v1/orders', data: params }),
  getOrder: (id: number) => request<ApiResponse<OrderItem & Record<string, any>>>({ url: `/api/v1/orders/${id}` }),
  createOrder: (data: {
    title: string
    description?: string
    category: string
    city: string
    location?: string
    budget: number
    deadline: string
    requirements?: string
  }) => request<ApiResponse>({ url: '/api/v1/orders', method: 'POST', data }),
  cancelOrder: (id: number) => request<ApiResponse>({ url: `/api/v1/orders/${id}`, method: 'DELETE' }),
  listMyOrders: () => request<ApiResponse<OrderItem[] | { list?: OrderItem[]; items?: OrderItem[] }>>({ url: '/api/v1/merchant/orders' }),

  applyOrder: (orderId: number, data: { message?: string }) => request<ApiResponse>({ url: `/api/v1/orders/${orderId}/apply`, method: 'POST', data }),
  listOrderApplications: (orderId: number) => request<ApiResponse<OrderApplicationItem[] | { list?: OrderApplicationItem[]; items?: OrderApplicationItem[] }>>({ url: `/api/v1/orders/${orderId}/applications` }),
  confirmApplication: (appId: number) => request<ApiResponse>({ url: `/api/v1/applications/${appId}/confirm`, method: 'PUT' }),
  listMyApplications: () => request<ApiResponse<OrderApplicationItem[] | { list?: OrderApplicationItem[]; items?: OrderApplicationItem[] }>>({ url: '/api/v1/blogger/applications' }),
  submitNote: (appId: number, data: { note_url: string }) => request<ApiResponse>({ url: `/api/v1/applications/${appId}/submit-note`, method: 'PUT', data }),
}
