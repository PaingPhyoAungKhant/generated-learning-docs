# Lesson 4.1: Infrastructure as Code

## Learning Objectives

By the end of this lesson, you will understand:

- What Infrastructure as Code (IaC) is and why it matters
- Benefits of IaC
- Terraform vs CloudFormation vs Pulumi
- Terraform basics (resources, providers, state)
- How to use Terraform for the Expense Tracker infrastructure
- Best practices for IaC

## What is Infrastructure as Code?

### Definition

**Infrastructure as Code (IaC)** is the practice of managing and provisioning infrastructure through machine-readable definition files, rather than through manual processes.

### Why IaC?

**Problems Solved**:
- **Consistency**: Same infrastructure every time
- **Version Control**: Track infrastructure changes
- **Reproducibility**: Recreate infrastructure easily
- **Documentation**: Code documents infrastructure
- **Automation**: No manual setup

### Benefits

- **Speed**: Provision infrastructure quickly
- **Reliability**: Reduce human error
- **Scalability**: Scale infrastructure easily
- **Cost Control**: Track and optimize costs
- **Compliance**: Enforce policies in code

## Terraform Basics

### What is Terraform?

**Terraform** is an open-source IaC tool by HashiCorp that uses declarative configuration files.

### Key Concepts

#### 1. Provider

A **provider** is a plugin that interacts with a cloud platform.

```hcl
provider "aws" {
  region = "us-east-1"
}
```

#### 2. Resource

A **resource** is a component of infrastructure.

```hcl
resource "aws_s3_bucket" "receipts" {
  bucket = "expense-tracker-receipts"
}
```

#### 3. State

**State** tracks the current state of infrastructure.

#### 4. Plan

**Plan** shows what changes will be made.

#### 5. Apply

**Apply** executes the plan.

## Expense Tracker: Terraform Configuration

### AWS S3 Bucket for Receipts

**File**: `infrastructure/s3.tf`

```hcl
terraform {
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region = "us-east-1"
}

resource "aws_s3_bucket" "receipts" {
  bucket = "expense-tracker-receipts-prod"
  
  tags = {
    Name        = "Expense Tracker Receipts"
    Environment = "production"
  }
}

resource "aws_s3_bucket_versioning" "receipts" {
  bucket = aws_s3_bucket.receipts.id
  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "receipts" {
  bucket = aws_s3_bucket.receipts.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}
```

### MongoDB Atlas Configuration

**File**: `infrastructure/mongodb.tf`

```hcl
provider "mongodbatlas" {
  public_key  = var.mongodb_atlas_public_key
  private_key = var.mongodb_atlas_private_key
}

resource "mongodbatlas_cluster" "main" {
  project_id   = var.mongodb_atlas_project_id
  name         = "expense-tracker-prod"
  cluster_type = "REPLICASET"
  
  provider_name               = "AWS"
  provider_instance_size_name = "M10"
  provider_region_name        = "US_EAST_1"
}
```

### Variables

**File**: `infrastructure/variables.tf`

```hcl
variable "mongodb_atlas_public_key" {
  description = "MongoDB Atlas Public Key"
  type        = string
  sensitive   = true
}

variable "mongodb_atlas_private_key" {
  description = "MongoDB Atlas Private Key"
  type        = string
  sensitive   = true
}

variable "environment" {
  description = "Environment name"
  type        = string
  default     = "production"
}
```

## Terraform Commands

### Initialize

```bash
terraform init
```

### Plan

```bash
terraform plan
```

### Apply

```bash
terraform apply
```

### Destroy

```bash
terraform destroy
```

## Best Practices

### 1. Use Modules

Organize code into reusable modules.

### 2. Version State

Store state in remote backend (S3, Terraform Cloud).

### 3. Use Variables

Don't hardcode values.

### 4. Tag Resources

Tag all resources for organization.

### 5. Separate Environments

Use different workspaces or directories for dev/staging/prod.

## Key Takeaways

1. **IaC manages infrastructure** through code
2. **Terraform is declarative** - describe desired state
3. **State tracks** current infrastructure
4. **Version control** infrastructure changes
5. **Separate environments** for dev/staging/prod

---

**Next Lesson**: [Lesson 4.2: Cloud Deployment](LESSON_4_2_CLOUD_DEPLOYMENT.md)

