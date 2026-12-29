variable "project_id" {
  description = "GCP sandbox Project ID"
  type        = string
}

variable "region" {
  description = "Primary GCP region (hosts frontend-subnet, client-vm, Cloud Router & Cloud NAT)"
  type        = string
  default     = "us-central1"
}

variable "zone" {
  description = "Primary GCP zone for client-vm"
  type        = string
  default     = "us-central1-a"
}

variable "secondary_region" {
  description = "Secondary GCP region (hosts backend-subnet & api-vm across the global VPC)"
  type        = string
  default     = "us-east1"
}

variable "secondary_zone" {
  description = "Secondary GCP zone for api-vm"
  type        = string
  default     = "us-east1-b"
}
