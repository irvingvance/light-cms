#!/bin/bash
docker exec project-db-1 sh -c 'mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" webapp articles' > backup.sql
