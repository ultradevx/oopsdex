// Oopsdex example: A JavaScript variable is put directly into an SQL query (NestJS)
//
// Open this file in VS Code with the Oopsdex extension. The query line
// below is underlined. Move the mouse over it to read why:
// a name like "x' OR 1=1--" changes the query and returns every user.

import { Controller, Get, Query } from '@nestjs/common';
import { DataSource } from 'typeorm';

@Controller('users')
export class UsersController {
  constructor(private readonly dataSource: DataSource) {}

  @Get()
  find(@Query('name') name: string) {
    return this.dataSource.query(`SELECT * FROM users WHERE name = '${name}'`);
  }
}
