data "virtaxinstall_cluster_config" "this" {
  release = { version = "0.1.18" }

  cluster = {
    name_servers = ["10.0.0.53"]
    ranges = [
      { name = "ports", use = "ports", blocks = ["203.0.113.10/32"], only = [{ from = 10000, to = 65535 }] },
      { name = "hosts", use = "hosts", blocks = ["203.0.113.11/32"] },
    ]
    worker = {
      outside = "eth0"
      storage = {
        pools = {
          data = {
            store    = "s3"
            endpoint = "https://s3.home.arpa"
            bucket   = "virtax-pool-0123456789"
            region   = "eu-central-1"
            prefix   = "cluster/data"
            size     = "1TiB"
          }
        }
      }
    }
  }

  control = [{ name = "ctl-0", ssh = "ubuntu@192.0.2.10", at = "10.0.1.10" }]
  worker = [
    { name = "worker-0", ssh = "ubuntu@192.0.2.20", at = "10.0.1.20" },
    { name = "worker-1", ssh = "ubuntu@192.0.2.21", at = "10.0.1.21" },
  ]
  ingress = [
    { name = "ingress-0", ssh = "ubuntu@192.0.2.30", at = "10.0.1.30", addresses = ["203.0.113.10", "203.0.113.11"] },
  ]
}

# A cluster file may hold a key, so the output that hands it on is sensitive.
output "cluster" {
  value     = data.virtaxinstall_cluster_config.this.rendered
  sensitive = true
}
