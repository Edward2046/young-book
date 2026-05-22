import request from './request'

export const getOrders = (params) => request.get('/api/admin/orders', { params })
