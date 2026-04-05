variable "aws_region" {
  type        = string
  description = "AWS region for FinSpark cloud footprint (MSK/EKS/RDS would attach here)."
  default     = "us-east-1"
}

variable "project" {
  type        = string
  default     = "finspark-telemetry"
}

variable "vpc_cidr" {
  type        = string
  default     = "10.42.0.0/16"
}
