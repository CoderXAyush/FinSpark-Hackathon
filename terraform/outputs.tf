output "vpc_id" {
  value       = aws_vpc.finspark.id
  description = "Attach MSK, EKS node groups, RDS subnets, and ElastiCache to this VPC."
}

output "public_subnet_id" {
  value = aws_subnet.public_a.id
}

output "private_subnet_id" {
  value = aws_subnet.private_a.id
}
