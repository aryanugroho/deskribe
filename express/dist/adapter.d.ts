import { Express, RequestHandler } from 'express';
interface RouteMeta {
    method: string;
    path: string;
    request_schema?: string;
    response_schema?: string;
}
/**
 * Deskribe wrapper for Express applications.
 * Intercepts route registrations to capture metadata for documentation generation.
 *
 * Usage:
 *   import { wrap, schema } from '@deskribe/express';
 *   const app = wrap(express());
 *   app.get('/users', handler);                          // tracked, schema unknown
 *   app.post('/orders', schema('CreateOrder', 'Order'), handler); // full schema
 *   app.listen(3000);
 */
export declare function wrap(app: Express): Express & {
    _deskribeRoutes: RouteMeta[];
};
/**
 * Schema hint middleware for Express routes.
 * Records request/response type names for OpenAPI generation.
 * Zero runtime overhead — the middleware itself is a no-op passthrough.
 *
 * Usage:
 *   app.post('/orders', schema('CreateOrderRequest', 'OrderResponse'), handler)
 *
 * For TypeScript generics style (type names extracted automatically):
 *   app.post('/orders', schema<CreateOrderRequest, OrderResponse>(), handler)
 */
export declare function schema<TReq = unknown, TRes = unknown>(requestName?: string, responseName?: string): RequestHandler;
export {};
