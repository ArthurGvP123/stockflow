import type {
  AdjustStockPayload,
  ApiErrorEnvelope,
  CreateOrderPayload,
  CreateProductPayload,
  Product,
  ProductListResponse,
  SalesOrder,
  SalesOrderListResponse,
  StockMovementListResponse,
  UpdateProductPayload,
} from '../types/api';

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly sku?: string;
  readonly available?: number;

  constructor(
    status: number,
    code: string,
    message: string,
    options?: { sku?: string; available?: number },
  ) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.sku = options?.sku;
    this.available = options?.available;
  }
}

function isErrorEnvelope(value: unknown): value is ApiErrorEnvelope {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const record = value as Record<string, unknown>;
  if (typeof record.error !== 'object' || record.error === null) {
    return false;
  }
  const errObj = record.error as Record<string, unknown>;
  return typeof errObj.code === 'string';
}

export async function parseErrorResponse(response: Response): Promise<ApiError> {
  const status = response.status;
  try {
    const body: unknown = await response.json();
    if (isErrorEnvelope(body)) {
      const { code, message, sku, available } = body.error;
      return new ApiError(status, code, message ?? code, { sku, available });
    }
  } catch {
    // Response body is not valid JSON; fall through to generic HTTP error.
  }

  return new ApiError(
    status,
    `HTTP_${status}`,
    response.statusText || `Request failed with status ${status}`,
  );
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const headers = new Headers(init?.headers);
  if (init?.body !== undefined && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const response = await fetch(path, {
    ...init,
    headers,
  });

  if (!response.ok) {
    throw await parseErrorResponse(response);
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return (await response.json()) as T;
}

export interface ListProductsParams {
  search?: string;
  page?: number;
  limit?: number;
}

export const apiClient = {
  listProducts(params: ListProductsParams = {}): Promise<ProductListResponse> {
    const query = new URLSearchParams();
    if (params.search !== undefined && params.search !== '') {
      query.set('search', params.search);
    }
    if (params.page !== undefined) {
      query.set('page', String(params.page));
    }
    if (params.limit !== undefined) {
      query.set('limit', String(params.limit));
    }
    const qs = query.toString();
    return request<ProductListResponse>(qs ? `/api/products?${qs}` : '/api/products');
  },

  createProduct(payload: CreateProductPayload): Promise<Product> {
    return request<Product>('/api/products', {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  },

  updateProduct(id: number, payload: UpdateProductPayload): Promise<Product> {
    return request<Product>(`/api/products/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    });
  },

  deleteProduct(id: number): Promise<void> {
    return request<void>(`/api/products/${id}`, {
      method: 'DELETE',
    });
  },

  adjustStock(id: number, payload: AdjustStockPayload): Promise<Product> {
    return request<Product>(`/api/products/${id}/stock`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  },

  listMovements(id: number): Promise<StockMovementListResponse> {
    return request<StockMovementListResponse>(`/api/products/${id}/movements`);
  },

  listOrders(): Promise<SalesOrderListResponse> {
    return request<SalesOrderListResponse>('/api/orders');
  },

  createOrder(payload: CreateOrderPayload, idempotencyKey?: string): Promise<SalesOrder> {
    const headers: Record<string, string> = {};
    if (idempotencyKey) {
      headers['Idempotency-Key'] = idempotencyKey;
    }
    return request<SalesOrder>('/api/orders', {
      method: 'POST',
      headers,
      body: JSON.stringify(payload),
    });
  },

  getOrder(id: number): Promise<SalesOrder> {
    return request<SalesOrder>(`/api/orders/${id}`);
  },

  cancelOrder(id: number): Promise<SalesOrder> {
    return request<SalesOrder>(`/api/orders/${id}/cancel`, {
      method: 'POST',
    });
  },
};
