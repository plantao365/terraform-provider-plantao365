terraform {
  required_providers {
    plantao365 = {
      source = "plantao365/plantao365"
    }
  }
}

# endpoint e token também podem vir de PLANTAO365_ENDPOINT e PLANTAO365_TOKEN.
provider "plantao365" {
  endpoint = "https://plantao.exemplo.com"
}
