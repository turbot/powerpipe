query "sqlite_db_query" {
  sql = <<-EOQ
    SELECT COUNT(*) AS "Total Albums" FROM albums;
  EOQ
}

query "duckdb_db_query" {
  sql = <<-EOQ
    SELECT COUNT(*) AS "Total Employees" FROM employee;
  EOQ
}

query "pipes_workspace_query" {
  sql = <<-EOQ
    select name from steampipe_connection where name = 'net_cli';
  EOQ
}