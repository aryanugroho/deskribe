import { INestApplication } from '@nestjs/common';
/**
 * Deskribe lifecycle hook for NestJS.
 * Call this immediately after app creation to enable automated route mapping.
 *
 * Usage:
 *   const app = await NestFactory.create(AppModule);
 *   await wrap(app);
 *   await app.listen(3000);
 */
export declare function wrap(app: INestApplication): Promise<void>;
