resource "sonatyperepo_repository_pypi_proxy" "pypi_proxy" {
  name   = "pypi-proxy-repo"
  online = true

  storage = {
    blob_store_name                = "default"
    strict_content_type_validation = false
  }

  proxy = {
    remote_url       = "https://pypi.org"
    content_max_age  = 1440
    metadata_max_age = 1440
  }

  negative_cache = {
    enabled      = true
    time_to_live = 1440
  }

  http_client = {
    blocked    = false
    auto_block = false
    connection = {
      enable_circular_redirects = true
      enable_cookies            = true
      retries                   = 0
      timeout                   = 60
      use_trust_store           = false
    }
  }
}

# A PyPI index that does not serve /simple, for example the PyTorch CPU wheels
# (Sonatype Nexus Repository 3.97.0 or later).
resource "sonatyperepo_repository_pypi_proxy" "pytorch_cpu" {
  name   = "pypi-pytorch-cpu"
  online = true

  storage = {
    blob_store_name                = "default"
    strict_content_type_validation = true
  }

  proxy = {
    remote_url       = "https://download.pytorch.org/whl"
    content_max_age  = 1440
    metadata_max_age = 1440
  }

  negative_cache = {
    enabled      = true
    time_to_live = 1440
  }

  http_client = {
    blocked    = false
    auto_block = true
  }

  pypi = {
    remote_index_path = "/cpu"
  }
}
