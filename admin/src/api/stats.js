import request from './request'

export const getStats = () => request.get('/api/admin/stats')
