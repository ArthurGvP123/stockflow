import { describe, expect, it } from 'vitest';
import { ApiError, parseErrorResponse } from './client';

describe('parseErrorResponse', () => {
  it('parses 409 INSUFFICIENT_STOCK envelope with sku and available', async () => {
    const res = new Response(
      JSON.stringify({
        error: {
          code: 'INSUFFICIENT_STOCK',
          sku: 'SKU-003',
          available: 4,
          message: 'insufficient stock for SKU-003 (available: 4)',
        },
      }),
      { status: 409, headers: { 'Content-Type': 'application/json' } },
    );

    const err = await parseErrorResponse(res);
    expect(err).toBeInstanceOf(ApiError);
    expect(err.status).toBe(409);
    expect(err.code).toBe('INSUFFICIENT_STOCK');
    expect(err.sku).toBe('SKU-003');
    expect(err.available).toBe(4);
    expect(err.message).toBe('insufficient stock for SKU-003 (available: 4)');
  });

  it('parses 409 PRODUCT_HAS_HISTORY envelope', async () => {
    const res = new Response(
      JSON.stringify({
        error: {
          code: 'PRODUCT_HAS_HISTORY',
        },
      }),
      { status: 409, headers: { 'Content-Type': 'application/json' } },
    );

    const err = await parseErrorResponse(res);
    expect(err.status).toBe(409);
    expect(err.code).toBe('PRODUCT_HAS_HISTORY');
    expect(err.message).toBe('PRODUCT_HAS_HISTORY');
  });

  it('falls back cleanly when response is not JSON', async () => {
    const res = new Response('Bad Gateway', { status: 502, statusText: 'Bad Gateway' });

    const err = await parseErrorResponse(res);
    expect(err.status).toBe(502);
    expect(err.code).toBe('HTTP_502');
    expect(err.message).toBe('Bad Gateway');
  });
});
