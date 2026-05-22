import request from './request'

export const getBloggers = (params) => request.get('/api/admin/bloggers', { params })
export const reviewBlogger = (userId, data) => request.put(`/api/admin/bloggers/${userId}/review`, data)
