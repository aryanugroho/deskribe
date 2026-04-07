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
const fs = __importStar(require("fs"));
const path = __importStar(require("path"));
const decorators_1 = require("./decorators");
/**
 * Deskribe lifecycle hook for NestJS.
 * Call this immediately after app creation to enable automated route mapping.
 *
 * Usage:
 *   const app = await NestFactory.create(AppModule);
 *   await wrap(app);
 *   await app.listen(3000);
 */
async function wrap(app) {
    if (process.env.DESKRIBE_SCAN !== 'true')
        return;
    console.log('[Deskribe] NestJS Scan mode active — mapping internal route tree...');
    const server = app.getHttpServer();
    const router = server._events.request._router || server._router;
    // Handle various Nest underlying engine configurations (Express/Fastify fallback)
    const routes = [];
    // High-level NestJS metadata discovery
    const container = app.container;
    const modules = container.getModules();
    modules.forEach((module) => {
        module.controllers.forEach((wrapper) => {
            const { instance, metatype } = wrapper;
            if (!instance)
                return;
            const controllerPath = Reflect.getMetadata('path', metatype) || '';
            const prototype = Object.getPrototypeOf(instance);
            const methodNames = Object.getOwnPropertyNames(prototype).filter((name) => name !== 'constructor');
            methodNames.forEach((methodName) => {
                const method = prototype[methodName];
                const pathSuffix = Reflect.getMetadata('path', method);
                const httpMethodCode = Reflect.getMetadata('method', method);
                if (httpMethodCode === undefined)
                    return;
                const methodsMap = {
                    0: 'GET', 1: 'POST', 2: 'PUT', 3: 'DELETE', 4: 'PATCH'
                };
                const meta = {
                    method: methodsMap[httpMethodCode] || 'UNKNOWN',
                    path: cleanPath(controllerPath, pathSuffix),
                };
                // Capture @DeskribeSchema metadata if present
                const schema = Reflect.getMetadata(decorators_1.DESKRIBE_SCHEMA_KEY, method);
                if (schema) {
                    meta.request_schema = schema.request;
                    meta.response_schema = schema.response;
                }
                routes.push(meta);
            });
        });
    });
    const outDir = path.join(process.cwd(), '.deskribe');
    fs.mkdirSync(outDir, { recursive: true });
    fs.writeFileSync(path.join(outDir, 'api.json'), JSON.stringify({
        source: 'nestjs',
        spec: 'openapi-3.x',
        routes
    }, null, 2));
    console.log(`[Deskribe] Successfully mapped ${routes.length} NestJS routes to .deskribe/api.json`);
    process.exit(0);
}
function cleanPath(controller, method) {
    let combined = `/${controller}/${method}`.replace(/\/+/g, '/');
    if (combined.length > 1 && combined.endsWith('/')) {
        combined = combined.slice(0, -1);
    }
    return combined;
}
