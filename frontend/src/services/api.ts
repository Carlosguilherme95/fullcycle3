import axios from 'axios';
import { Order, CreateOrderRequest, CreateOrderResponse, ListOrdersResponse } from '../types/order';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const orderService = {
  // Listar todas as orders
  listOrders: async (): Promise<ListOrdersResponse> => {
    const response = await api.get<ListOrdersResponse>('/order');
    return response.data;
  },

  // Criar nova order
  createOrder: async (orderData: CreateOrderRequest): Promise<CreateOrderResponse> => {
    const response = await api.post<CreateOrderResponse>('/order', orderData);
    return response.data;
  },

  // Health check
  healthCheck: async (): Promise<any> => {
    const response = await api.get('/health');
    return response.data;
  },
};

export default api; 