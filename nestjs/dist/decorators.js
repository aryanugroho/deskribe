"use strict";
Object.defineProperty(exports, "__esModule", { value: true });
exports.DeskribeSchema = exports.DESKRIBE_SCHEMA_KEY = void 0;
const common_1 = require("@nestjs/common");
exports.DESKRIBE_SCHEMA_KEY = 'deskribe:schema';
/**
 * Decorator to add Deskribe schema hints directly to NestJS controllers.
 *
 * Usage:
 *   @Post()
 *   @DeskribeSchema({ request: 'CreateOrderDto', response: 'OrderResponse' })
 *   create(@Body() dto: CreateOrderDto) { ... }
 */
const DeskribeSchema = (options) => (0, common_1.SetMetadata)(exports.DESKRIBE_SCHEMA_KEY, options);
exports.DeskribeSchema = DeskribeSchema;
