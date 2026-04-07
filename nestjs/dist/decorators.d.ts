export declare const DESKRIBE_SCHEMA_KEY = "deskribe:schema";
export interface DeskribeSchemaOptions {
    request?: string;
    response?: string;
}
/**
 * Decorator to add Deskribe schema hints directly to NestJS controllers.
 *
 * Usage:
 *   @Post()
 *   @DeskribeSchema({ request: 'CreateOrderDto', response: 'OrderResponse' })
 *   create(@Body() dto: CreateOrderDto) { ... }
 */
export declare const DeskribeSchema: (options: DeskribeSchemaOptions) => import("@nestjs/common").CustomDecorator<string>;
