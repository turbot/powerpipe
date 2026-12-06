query "pipes_workspace_query" {
  sql = <<-EOQ
    select name from steampipe_connection where name = 'net_cli';
  EOQ
}
