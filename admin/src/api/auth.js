import request from './request'

export const login = (data) => request.post('/api/admin/login', data)
