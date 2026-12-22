terraform {
  required_providers {
    virtaxinstall = {
      source = "boxd-sh/virtaxinstall"
    }
  }
}

data "virtaxinstall_cluster_config" "this" {
  release = { version = "0.1.18" }

  cluster = {
    ranges = [
      { name = "ports", use = "ports", blocks = ["203.0.113.10/32"] },
      { name = "hosts", use = "hosts", blocks = ["203.0.113.11/32"] },
    ]
    worker = {
      outside = "eth0"
      storage = { pools = { data = { store = "gcs", bucket = "virtax-pool", prefix = "cluster", size = "1TiB" } } }
    }
  }

  control = [{ name = "ctl-0", ssh = "ubuntu@192.0.2.10", at = "10.0.1.10" }]
  worker  = [{ name = "worker-0", ssh = "ubuntu@192.0.2.20", at = "10.0.1.20" }]
  ingress = [{ name = "ingress-0", ssh = "ubuntu@192.0.2.30", at = "10.0.1.30", addresses = ["203.0.113.10", "203.0.113.11"] }]
}

output "cluster" {
  value     = data.virtaxinstall_cluster_config.this.rendered
  sensitive = true
}
