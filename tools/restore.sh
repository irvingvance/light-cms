#!/bin/bash
docker exec -i project-db-1 sh -c 'exec mysql -uroot -p"$MYSQL_ROOT_PASSWORD" webapp' < backup.sql
