# Cloud mock: isolated VPC + subnets demonstrating where MSK, EKS/workloads, RDS (Postgres),
# and ElastiCache (Redis) would land. On-Prem parity is proven via docker-compose locally.

resource "aws_vpc" "finspark" {
  cidr_block           = var.vpc_cidr
  enable_dns_hostnames = true
  enable_dns_support   = true

  tags = {
    Name    = "${var.project}-vpc"
    Project = var.project
  }
}

resource "aws_subnet" "public_a" {
  vpc_id                  = aws_vpc.finspark.id
  cidr_block              = cidrsubnet(var.vpc_cidr, 8, 1)
  availability_zone       = "${var.aws_region}a"
  map_public_ip_on_launch = true

  tags = {
    Name    = "${var.project}-public-a"
    Project = var.project
    Tier    = "public"
  }
}

resource "aws_subnet" "private_a" {
  vpc_id            = aws_vpc.finspark.id
  cidr_block        = cidrsubnet(var.vpc_cidr, 8, 10)
  availability_zone = "${var.aws_region}a"

  tags = {
    Name    = "${var.project}-private-a"
    Project = var.project
    Tier    = "private"
  }
}

resource "aws_internet_gateway" "igw" {
  vpc_id = aws_vpc.finspark.id
  tags = {
    Name    = "${var.project}-igw"
    Project = var.project
  }
}

resource "aws_route_table" "public" {
  vpc_id = aws_vpc.finspark.id
  route {
    cidr_block = "0.0.0.0/0"
    gateway_id = aws_internet_gateway.igw.id
  }
  tags = {
    Name    = "${var.project}-public-rt"
    Project = var.project
  }
}

resource "aws_route_table_association" "public_a" {
  subnet_id      = aws_subnet.public_a.id
  route_table_id = aws_route_table.public.id
}
