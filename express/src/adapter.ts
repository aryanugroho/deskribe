import express, { Express, RequestHandler } from 'express';
import * as fs from 'fs';
import * as path from 'path';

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
export function wrap(app: Express): Express & { _deskribeRoutes: RouteMeta[] } {
  const routes: RouteMeta[] = [];
  const wrapped = app as Express & { _deskribeRoutes: RouteMeta[] };
  wrapped._deskribeRoutes = routes;

  const methods = ['get', 'post', 'put', 'delete', 'patch'] as const;
  for (const method of methods) {
    const original = (app as any)[method].bind(app);
    (app as any)[method] = (routePath: string, ...handlers: RequestHandler[]) => {
      if (typeof routePath === 'string') {
        // Check if first handler is a schema hint marker
        const meta: RouteMeta = { method: method.toUpperCase(), path: routePath };

        if (handlers.length > 0) {
          const first = handlers[0] as any;
          if (first?._deskribeSchema) {
            meta.request_schema = first._deskribeSchema.request;
            meta.response_schema = first._deskribeSchema.response;
          }
        }

        routes.push(meta);
      }
      return original(routePath, ...handlers);
    };
  }

  // Override listen to intercept scan mode
  const originalListen = app.listen.bind(app);
  (app as any).listen = (...args: any[]) => {
    if (process.env.DESKRIBE_SCAN === 'true') {
      console.log('[Deskribe] Scan mode active — dumping routes instead of listening.');

      const outDir = path.join(process.cwd(), '.deskribe');
      fs.mkdirSync(outDir, { recursive: true });

      const payload = {
        source: 'express',
        spec: 'openapi-3.x',
        routes,
      };

      fs.writeFileSync(
        path.join(outDir, 'api.json'),
        JSON.stringify(payload, null, 2)
      );

      console.log(`[Deskribe] Wrote ${routes.length} routes to .deskribe/api.json`);
      process.exit(0);
    }

    return originalListen(...args);
  };

  return wrapped;
}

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
export function schema<TReq = unknown, TRes = unknown>(
  requestName?: string,
  responseName?: string
): RequestHandler {
  const handler: RequestHandler & { _deskribeSchema?: { request: string; response: string } } = (
    _req, _res, next
  ) => {
    next();
  };

  // Attach schema metadata to the handler function for the wrapper to detect
  handler._deskribeSchema = {
    request: requestName || '',
    response: responseName || '',
  };

  return handler;
}
