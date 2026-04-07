"use strict";
var __createBinding = (this && this.__createBinding) || (Object.create ? (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    var desc = Object.getOwnPropertyDescriptor(m, k);
    if (!desc || ("get" in desc ? !m.__esModule : desc.writable || desc.configurable)) {
      desc = { enumerable: true, get: function() { return m[k]; } };
    }
    Object.defineProperty(o, k2, desc);
}) : (function(o, m, k, k2) {
    if (k2 === undefined) k2 = k;
    o[k2] = m[k];
}));
var __setModuleDefault = (this && this.__setModuleDefault) || (Object.create ? (function(o, v) {
    Object.defineProperty(o, "default", { enumerable: true, value: v });
}) : function(o, v) {
    o["default"] = v;
});
var __importStar = (this && this.__importStar) || (function () {
    var ownKeys = function(o) {
        ownKeys = Object.getOwnPropertyNames || function (o) {
            var ar = [];
            for (var k in o) if (Object.prototype.hasOwnProperty.call(o, k)) ar[ar.length] = k;
            return ar;
        };
        return ownKeys(o);
    };
    return function (mod) {
        if (mod && mod.__esModule) return mod;
        var result = {};
        if (mod != null) for (var k = ownKeys(mod), i = 0; i < k.length; i++) if (k[i] !== "default") __createBinding(result, mod, k[i]);
        __setModuleDefault(result, mod);
        return result;
    };
})();
Object.defineProperty(exports, "__esModule", { value: true });
exports.wrap = wrap;
exports.schema = schema;
const fs = __importStar(require("fs"));
const path = __importStar(require("path"));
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
function wrap(app) {
    const routes = [];
    const wrapped = app;
    wrapped._deskribeRoutes = routes;
    const methods = ['get', 'post', 'put', 'delete', 'patch'];
    for (const method of methods) {
        const original = app[method].bind(app);
        app[method] = (routePath, ...handlers) => {
            if (typeof routePath === 'string') {
                // Check if first handler is a schema hint marker
                const meta = { method: method.toUpperCase(), path: routePath };
                if (handlers.length > 0) {
                    const first = handlers[0];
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
    app.listen = (...args) => {
        if (process.env.DESKRIBE_SCAN === 'true') {
            console.log('[Deskribe] Scan mode active — dumping routes instead of listening.');
            const outDir = path.join(process.cwd(), '.deskribe');
            fs.mkdirSync(outDir, { recursive: true });
            const payload = {
                source: 'express',
                spec: 'openapi-3.x',
                routes,
            };
            fs.writeFileSync(path.join(outDir, 'api.json'), JSON.stringify(payload, null, 2));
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
function schema(requestName, responseName) {
    const handler = (_req, _res, next) => {
        next();
    };
    // Attach schema metadata to the handler function for the wrapper to detect
    handler._deskribeSchema = {
        request: requestName || '',
        response: responseName || '',
    };
    return handler;
}
