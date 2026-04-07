import { INestApplication } from '@nestjs/common';
import { NestFactory } from '@nestjs/core';
import * as fs from 'fs';
import * as path from 'path';
import { DESKRIBE_SCHEMA_KEY, DeskribeSchemaOptions } from './decorators';

interface RouteMeta {
  method: string;
  path: string;
  request_schema?: string;
  response_schema?: string;
}

/**
 * Deskribe lifecycle hook for NestJS.
 * Call this immediately after app creation to enable automated route mapping.
 *
 * Usage:
 *   const app = await NestFactory.create(AppModule);
 *   await wrap(app);
 *   await app.listen(3000);
 */
export async function wrap(app: INestApplication): Promise<void> {
  if (process.env.DESKRIBE_SCAN !== 'true') return;

  console.log('[Deskribe] NestJS Scan mode active — mapping internal route tree...');

  const server = app.getHttpServer();
  const router = server._events.request._router || server._router; 
  // Handle various Nest underlying engine configurations (Express/Fastify fallback)
  
  const routes: RouteMeta[] = [];
  
  // High-level NestJS metadata discovery
  const container = (app as any).container;
  const modules = container.getModules();

  modules.forEach((module: any) => {
    module.controllers.forEach((wrapper: any) => {
      const { instance, metatype } = wrapper;
      if (!instance) return;

      const controllerPath = Reflect.getMetadata('path', metatype) || '';
      
      const prototype = Object.getPrototypeOf(instance);
      const methodNames = Object.getOwnPropertyNames(prototype).filter(
        (name) => name !== 'constructor'
      );

      methodNames.forEach((methodName) => {
        const method = prototype[methodName];
        const pathSuffix = Reflect.getMetadata('path', method);
        const httpMethodCode = Reflect.getMetadata('method', method);

        if (httpMethodCode === undefined) return;

        const methodsMap: Record<number, string> = {
          0: 'GET', 1: 'POST', 2: 'PUT', 3: 'DELETE', 4: 'PATCH'
        };

        const meta: RouteMeta = {
          method: methodsMap[httpMethodCode] || 'UNKNOWN',
          path: cleanPath(controllerPath, pathSuffix),
        };

        // Capture @DeskribeSchema metadata if present
        const schema = Reflect.getMetadata(DESKRIBE_SCHEMA_KEY, method) as DeskribeSchemaOptions;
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

  fs.writeFileSync(
    path.join(outDir, 'api.json'),
    JSON.stringify({
      source: 'nestjs',
      spec: 'openapi-3.x',
      routes
    }, null, 2)
  );

  console.log(`[Deskribe] Successfully mapped ${routes.length} NestJS routes to .deskribe/api.json`);
  process.exit(0);
}

function cleanPath(controller: string, method: string): string {
  let combined = `/${controller}/${method}`.replace(/\/+/g, '/');
  if (combined.length > 1 && combined.endsWith('/')) {
    combined = combined.slice(0, -1);
  }
  return combined;
}
