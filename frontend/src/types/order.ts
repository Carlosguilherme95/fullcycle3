export interface Order {
  id: string;
  customer_name: string;
  product_name: string;
  quantity: number;
  total_price: number;
  status: string;
  created_at: string;
  updated_at: string;
}

export interface CreateOrderRequest {
  customer_name: string;
  product_name: string;
  quantity: number;
  total_price: number;
  status: string;
}

export interface CreateOrderResponse {
  message: string;
  order: Order;
}

export interface ListOrdersResponse {
  orders: Order[];
  count: number;
} 