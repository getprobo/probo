#!/usr/bin/env bash
# Copyright (c) 2026 Probo Inc <hello@probo.com>.
#
# Permission is hereby granted, free of charge, to any person obtaining a copy
# of this software and associated documentation files (the "Software"), to deal
# in the Software without restriction, including without limitation the rights
# to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
# copies of the Software, and to permit persons to whom the Software is
# furnished to do so, subject to the following conditions:
#
# The above copyright notice and this permission notice shall be included in
# all copies or substantial portions of the Software.
#
# THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
# IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
# FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
# AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
# LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
# OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
# SOFTWARE.

# Seed a fresh fakecloud with one organization of three accounts, a
# ProboAudit role in each, and one EC2 instance, RDS database, and
# CloudFront distribution per account. The management account also gets
# one example of each compute and data kind, and one example of each
# network kind. S3 is created in us-east-1 and listed account-wide.
# The other nine compute and data kinds, and the regional network
# kinds, are created in us-east-1. The hosted zone is account-wide.
# Run it, do not source it:
#
#   ./contrib/fakecloud-seed.sh http://localhost:8080/federation/<organization-id>
#
# The issuer is the URL on the AWS connect page. The subject defaults to
# its last path segment. fakecloud keeps this state in memory, so run it
# again after make stack-down. A second run keeps the organization and
# does not add another instance, database, distribution, or compute and
# data example. It does create the network examples again. The database
# is removed unless its engine container becomes ready, so this waits
# for that. Compose points fakecloud at a socket proxy, not the host
# socket. The proxy allows the calls that pull, create, start, and
# inspect that engine container.

set -euo pipefail

ENDPOINT="${FAKECLOUD_ENDPOINT:-http://127.0.0.1:4566}"
MANAGEMENT_ACCOUNT="123456789012"
ROLE_NAME="ProboAudit"
AUDIENCE="sts.amazonaws.com"
THUMBPRINT="0000000000000000000000000000000000000000"

usage() {
	printf 'usage: %s <issuer-url> [subject]\n' "$0" >&2
}

if [[ $# -lt 1 || $# -gt 2 ]]; then
	usage
	exit 1
fi

ISSUER="${1%/}"
if [[ ${ISSUER} != http://* && ${ISSUER} != https://* ]]; then
	printf 'issuer must be an absolute http or https URL\n' >&2
	exit 1
fi

ISSUER_HOST="${ISSUER#http://}"
ISSUER_HOST="${ISSUER_HOST#https://}"
SUBJECT="${2:-${ISSUER_HOST##*/}}"
PROVIDER_ARN="arn:aws:iam::${MANAGEMENT_ACCOUNT}:oidc-provider/${ISSUER_HOST}"

export AWS_ACCESS_KEY_ID="test"
export AWS_SECRET_ACCESS_KEY="test"
export AWS_SESSION_TOKEN=""
export AWS_EC2_METADATA_DISABLED="true"
export AWS_ENDPOINT_URL="${ENDPOINT}"
export AWS_DEFAULT_REGION="us-east-1"
export AWS_PAGER=""
export AWS_CONFIG_FILE="/dev/null"
export AWS_SHARED_CREDENTIALS_FILE="/dev/null"
unset AWS_PROFILE || true

aws() {
	command aws --endpoint-url "${ENDPOINT}" "$@"
}

# Some creates are the seed's own "already there" signal. Keep those and
# fail on every other error.
ignore_exists() {
	local err

	if err="$(aws "$@" 2>&1 >/dev/null)"; then
		return 0
	fi

	case "${err}" in
	*AlreadyInOrganizationException*|*EntityAlreadyExists*|*DBInstanceAlreadyExists*|*DistributionAlreadyExists*|*BucketAlreadyOwnedByYou*|*ResourceConflictException*|*ResourceInUseException*|*DuplicateLoadBalancerName*)
		return 0
		;;
	esac

	printf '%s\n' "${err}" >&2
	return 1
}

use_management_credentials() {
	export AWS_ACCESS_KEY_ID="test"
	export AWS_SECRET_ACCESS_KEY="test"
	export AWS_SESSION_TOKEN=""
}

trust_policy() {
	cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"Federated": "${PROVIDER_ARN}"},
    "Action": "sts:AssumeRoleWithWebIdentity",
    "Condition": {
      "StringEquals": {
        "${ISSUER_HOST}:aud": "${AUDIENCE}",
        "${ISSUER_HOST}:sub": "${SUBJECT}"
      }
    }
  }]
}
EOF
}

create_audit_role() {
	ignore_exists iam create-role \
		--role-name "${ROLE_NAME}" \
		--assume-role-policy-document "$(trust_policy)"
}

distribution_config() {
	local account_id="$1"

	cat <<EOF
{
  "CallerReference": "seed-cdn-${account_id}",
  "Comment": "seed",
  "Enabled": true,
  "Origins": {
    "Quantity": 1,
    "Items": [
      {
        "Id": "primary",
        "DomainName": "origin.example.com",
        "CustomOriginConfig": {
          "HTTPPort": 80,
          "HTTPSPort": 443,
          "OriginProtocolPolicy": "https-only"
        }
      }
    ]
  },
  "DefaultCacheBehavior": {
    "TargetOriginId": "primary",
    "ViewerProtocolPolicy": "redirect-to-https",
    "ForwardedValues": {
      "QueryString": false,
      "Cookies": {"Forward": "none"}
    },
    "MinTTL": 0
  }
}
EOF
}

create_db_instance() {
	local attempt

	for attempt in 1 2 3; do
		if ! db_instance_exists; then
			ignore_exists rds create-db-instance \
				--region "${AWS_DEFAULT_REGION}" \
				--db-instance-identifier seed-app \
				--db-instance-class db.t3.micro \
				--engine postgres \
				--engine-version 16.3 \
				--master-username admin \
				--master-user-password secret123 \
				--allocated-storage 20
		fi
		if wait_for_db_instance seed-app; then
			return
		fi
	done

	printf 'RDS database seed-app did not become available\n' >&2
	exit 1
}

db_instance_exists() {
	aws rds describe-db-instances \
		--region "${AWS_DEFAULT_REGION}" \
		--db-instance-identifier seed-app \
		>/dev/null 2>&1
}

wait_for_db_instance() {
	local identifier="$1"
	local attempt state

	for attempt in $(seq 1 45); do
		if ! state="$(aws rds describe-db-instances \
			--db-instance-identifier "${identifier}" \
			--query 'DBInstances[0].DBInstanceStatus' \
			--output text 2>/dev/null)"; then
			return 1
		fi
		if [[ ${state} == "available" ]]; then
			return 0
		fi
		sleep 1
	done

	return 1
}

# Resources live in the account whose credentials are active, in
# AWS_DEFAULT_REGION. A later run finds the same names and leaves them.
seed_discovered_assets() {
	local account_id="$1"

	ensure_instance
	create_db_instance
	ensure_distribution "${account_id}"
}

ensure_instance() {
	local ids=()
	local id
	local described

	# The describe status has to be read before the loop. A process
	# substitution would hide a failure, the loop would see no ids, and
	# run-instances would add another seed-web.
	if ! described="$(aws ec2 describe-instances \
		--region "${AWS_DEFAULT_REGION}" \
		--query 'Reservations[].Instances[?State.Name!=`terminated` && Tags[?Key==`Name` && Value==`seed-web`]].InstanceId[]' \
		--output text)"; then
		return 1
	fi

	while IFS= read -r id; do
		if [[ -n ${id} && ${id} != "None" ]]; then
			ids+=("${id}")
		fi
	done < <(printf '%s\n' "${described}" | tr '\t' '\n')

	if [[ ${#ids[@]} -eq 0 ]]; then
		aws ec2 run-instances \
			--region "${AWS_DEFAULT_REGION}" \
			--image-id ami-0seed000000000001 \
			--instance-type t3.micro \
			--count 1 \
			--tag-specifications 'ResourceType=instance,Tags=[{Key=Name,Value=seed-web}]' \
			>/dev/null
		return
	fi

	if [[ ${#ids[@]} -gt 1 ]]; then
		aws ec2 terminate-instances \
			--region "${AWS_DEFAULT_REGION}" \
			--instance-ids "${ids[@]:1}" \
			>/dev/null
	fi
}

distribution_caller_exists() {
	local want="$1"
	local id ref ids

	ids="$(aws cloudfront list-distributions \
		--query 'DistributionList.Items[].Id' \
		--output text 2>/dev/null || true)"
	if [[ -z ${ids} || ${ids} == "None" ]]; then
		return 1
	fi

	for id in ${ids}; do
		ref="$(aws cloudfront get-distribution-config \
			--id "${id}" \
			--query 'DistributionConfig.CallerReference' \
			--output text)"
		if [[ ${ref} == "${want}" ]]; then
			return 0
		fi
	done

	return 1
}

ensure_distribution() {
	local account_id="$1"
	local caller="seed-cdn-${account_id}"

	if distribution_caller_exists "${caller}"; then
		return
	fi

	ignore_exists cloudfront create-distribution \
		--distribution-config "$(distribution_config "${account_id}")"
	if ! distribution_caller_exists "${caller}"; then
		printf 'CloudFront distribution %s was not created\n' "${caller}" >&2
		exit 1
	fi
}

wait_for_account() {
	local request_id="$1"
	local attempt state

	for attempt in $(seq 1 30); do
		state="$(aws organizations describe-create-account-status \
			--create-account-request-id "${request_id}" \
			--query 'CreateAccountStatus.State' \
			--output text)"
		if [[ ${state} == "SUCCEEDED" ]]; then
			aws organizations describe-create-account-status \
				--create-account-request-id "${request_id}" \
				--query 'CreateAccountStatus.AccountId' \
				--output text
			return
		fi
		if [[ ${state} == "FAILED" ]]; then
			printf 'creating account failed for request %s\n' "${request_id}" >&2
			exit 1
		fi
		sleep 1
	done

	printf 'timed out waiting for account request %s\n' "${request_id}" >&2
	exit 1
}

create_member() {
	local name="$1"
	local email="$2"
	local dest="$3"
	local request_id account_id creds

	account_id="$(aws organizations list-accounts \
		--query "Accounts[?Email=='${email}'].Id | [0]" \
		--output text)"
	if [[ -z ${account_id} || ${account_id} == "None" ]]; then
		request_id="$(aws organizations create-account \
			--email "${email}" \
			--account-name "${name}" \
			--query 'CreateAccountStatus.Id' \
			--output text)"
		account_id="$(wait_for_account "${request_id}")"
	fi

	creds="$(curl -fsS -X POST "${ENDPOINT}/_fakecloud/iam/create-admin" \
		-H 'content-type: application/json' \
		-d "$(printf '{"accountId":"%s","userName":"admin"}' "${account_id}")")"
	export AWS_ACCESS_KEY_ID="$(printf '%s' "${creds}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["accessKeyId"])')"
	export AWS_SECRET_ACCESS_KEY="$(printf '%s' "${creds}" | python3 -c 'import json,sys; print(json.load(sys.stdin)["secretAccessKey"])')"
	export AWS_SESSION_TOKEN=""

	create_audit_role
	seed_discovered_assets "${account_id}"
	use_management_credentials
	printf -v "${dest}" '%s' "arn:aws:iam::${account_id}:role/${ROLE_NAME}"
}

lambda_trust_policy() {
	cat <<EOF
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"Service": "lambda.amazonaws.com"},
    "Action": "sts:AssumeRole"
  }]
}
EOF
}

# Two default subnets in different zones. fakecloud creates one per
# zone with the account's default VPC, so the seed does not invent ids.
two_default_subnets() {
	local region="$1"
	local described id zone seen
	local -a ids=()
	local -a zones=()

	described="$(aws ec2 describe-subnets \
		--region "${region}" \
		--filters Name=default-for-az,Values=true \
		--query 'Subnets[].[SubnetId,AvailabilityZone]' \
		--output text)"

	while read -r id zone; do
		if [[ -z ${id} || ${id} == "None" || -z ${zone} ]]; then
			continue
		fi
		seen=" ${zones[*]+${zones[*]}} "
		if [[ ${seen} == *" ${zone} "* ]]; then
			continue
		fi
		ids+=("${id}")
		zones+=("${zone}")
		if [[ ${#ids[@]} -eq 2 ]]; then
			break
		fi
	done <<< "${described}"

	if [[ ${#ids[@]} -ne 2 ]]; then
		printf 'need two default subnets in %s\n' "${region}" >&2
		exit 1
	fi

	printf '%s %s\n' "${ids[0]}" "${ids[1]}"
}

# One example of each compute and data kind, in the management account.
# The load balancer and the cluster use two of those default subnets.
# The snapshot is of this account's seed-app database.
# The subnet group uses two default subnets. fakecloud's
# automated-backup list is always empty, so that kind is not seeded.
seed_compute_and_data() {
	local region="us-east-1"
	local lambda_role="arn:aws:iam::${MANAGEMENT_ACCOUNT}:role/ProboLambda"
	local zip
	local api
	local subnet_pair
	local -a subnets

	ignore_exists iam create-role \
		--role-name ProboLambda \
		--assume-role-policy-document "$(lambda_trust_policy)"

	ignore_exists s3api create-bucket \
		--bucket probo-audit \
		--region "${region}"

	if ! aws lambda get-function \
		--function-name probo-audit \
		--region "${region}" \
		>/dev/null 2>&1; then
		zip="$(mktemp)"
		python3 -c 'import sys, zipfile
with zipfile.ZipFile(sys.argv[1], "w") as archive:
    archive.writestr("index.py", "def handler(event, context):\n    return {}\n")' "${zip}"
		aws lambda create-function \
			--function-name probo-audit \
			--runtime python3.12 \
			--role "${lambda_role}" \
			--handler index.handler \
			--memory-size 128 \
			--timeout 3 \
			--zip-file "fileb://${zip}" \
			--region "${region}" \
			>/dev/null
		rm -f "${zip}"
	fi

	subnet_pair="$(two_default_subnets "${region}")"
	read -r -a subnets <<< "${subnet_pair}"

	ignore_exists elbv2 create-load-balancer \
		--name probo-audit \
		--type application \
		--scheme internet-facing \
		--subnets "${subnets[0]}" "${subnets[1]}" \
		--region "${region}"

	ignore_exists dynamodb create-table \
		--table-name probo-audit \
		--attribute-definitions AttributeName=pk,AttributeType=S \
		--key-schema AttributeName=pk,KeyType=HASH \
		--billing-mode PAY_PER_REQUEST \
		--region "${region}"

	if ! aws rds describe-db-subnet-groups \
		--db-subnet-group-name probo-audit \
		--region "${region}" \
		>/dev/null 2>&1; then
		aws rds create-db-subnet-group \
			--db-subnet-group-name probo-audit \
			--db-subnet-group-description probo-audit \
			--subnet-ids "${subnets[0]}" "${subnets[1]}" \
			--region "${region}" \
			>/dev/null
	fi

	if ! aws rds describe-db-parameter-groups \
		--db-parameter-group-name probo-audit \
		--region "${region}" \
		>/dev/null 2>&1; then
		aws rds create-db-parameter-group \
			--db-parameter-group-name probo-audit \
			--db-parameter-group-family postgres16 \
			--description probo-audit \
			--region "${region}" \
			>/dev/null
	fi

	if ! aws rds describe-db-snapshots \
		--db-snapshot-identifier probo-audit \
		--region "${region}" \
		>/dev/null 2>&1; then
		aws rds create-db-snapshot \
			--db-snapshot-identifier probo-audit \
			--db-instance-identifier seed-app \
			--region "${region}" \
			>/dev/null
	fi

	ignore_exists eks create-cluster \
		--name probo-audit \
		--kubernetes-version 1.31 \
		--role-arn "arn:aws:iam::${MANAGEMENT_ACCOUNT}:role/${ROLE_NAME}" \
		--resources-vpc-config "subnetIds=${subnets[0]},${subnets[1]},endpointPublicAccess=true" \
		--region "${region}"

	ignore_exists ecs create-cluster \
		--cluster-name probo-audit \
		--region "${region}"
	if ! aws ecs describe-services \
		--cluster probo-audit \
		--services probo-audit \
		--region "${region}" \
		--query 'length(services[?status==`ACTIVE`])' \
		--output text | grep -qx 1; then
		aws ecs register-task-definition \
			--family probo-audit \
			--container-definitions '[{"name":"probo-audit","image":"public.ecr.aws/docker/library/busybox:1.36"}]' \
			--region "${region}" \
			>/dev/null
		aws ecs create-service \
			--cluster probo-audit \
			--service-name probo-audit \
			--task-definition probo-audit \
			--launch-type FARGATE \
			--desired-count 1 \
			--region "${region}" \
			>/dev/null
	fi

	api="$(aws apigateway get-rest-apis \
		--region "${region}" \
		--query "items[?name=='probo-audit'].id | [0]" \
		--output text)"
	if [[ -z ${api} || ${api} == "None" ]]; then
		aws apigateway create-rest-api \
			--name probo-audit \
			--endpoint-configuration types=REGIONAL \
			--region "${region}" \
			>/dev/null
	fi
}

# One named example of each network kind the inventory sync lists. The
# customer gateway is not itself a kind; the VPN connection needs it.
# Calls stay in AWS_DEFAULT_REGION, which this script sets to us-east-1.
seed_network() {
	local vpc_id subnet_id allocation_id igw_id tgw_id
	local default_vpc_id peering_id cgw_id

	vpc_id="$(aws ec2 create-vpc \
		--cidr-block 10.1.0.0/16 \
		--tag-specifications 'ResourceType=vpc,Tags=[{Key=Name,Value=inventory-vpc}]' \
		--query 'Vpc.VpcId' \
		--output text)"
	aws ec2 create-security-group \
		--group-name inventory-sg \
		--description "Inventory example" \
		--vpc-id "${vpc_id}" \
		--tag-specifications 'ResourceType=security-group,Tags=[{Key=Name,Value=inventory-sg}]' \
		>/dev/null
	subnet_id="$(aws ec2 create-subnet \
		--vpc-id "${vpc_id}" \
		--cidr-block 10.1.1.0/24 \
		--availability-zone "${AWS_DEFAULT_REGION}a" \
		--tag-specifications 'ResourceType=subnet,Tags=[{Key=Name,Value=inventory-subnet}]' \
		--query 'Subnet.SubnetId' \
		--output text)"
	allocation_id="$(aws ec2 allocate-address \
		--domain vpc \
		--tag-specifications 'ResourceType=elastic-ip,Tags=[{Key=Name,Value=inventory-address}]' \
		--query 'AllocationId' \
		--output text)"
	aws ec2 create-nat-gateway \
		--subnet-id "${subnet_id}" \
		--allocation-id "${allocation_id}" \
		--tag-specifications 'ResourceType=natgateway,Tags=[{Key=Name,Value=inventory-nat}]' \
		>/dev/null
	igw_id="$(aws ec2 create-internet-gateway \
		--tag-specifications 'ResourceType=internet-gateway,Tags=[{Key=Name,Value=inventory-igw}]' \
		--query 'InternetGateway.InternetGatewayId' \
		--output text)"
	aws ec2 attach-internet-gateway \
		--internet-gateway-id "${igw_id}" \
		--vpc-id "${vpc_id}" \
		>/dev/null
	tgw_id="$(aws ec2 create-transit-gateway \
		--options AmazonSideAsn=64512 \
		--tag-specifications 'ResourceType=transit-gateway,Tags=[{Key=Name,Value=inventory-tgw}]' \
		--query 'TransitGateway.TransitGatewayId' \
		--output text)"
	default_vpc_id="$(aws ec2 describe-vpcs \
		--filters Name=is-default,Values=true \
		--query 'Vpcs[0].VpcId' \
		--output text)"
	if [[ -z ${default_vpc_id} || ${default_vpc_id} == "None" ]]; then
		printf 'default vpc missing; cannot seed a peering\n' >&2
		exit 1
	fi
	peering_id="$(aws ec2 create-vpc-peering-connection \
		--vpc-id "${vpc_id}" \
		--peer-vpc-id "${default_vpc_id}" \
		--tag-specifications 'ResourceType=vpc-peering-connection,Tags=[{Key=Name,Value=inventory-peering}]' \
		--query 'VpcPeeringConnection.VpcPeeringConnectionId' \
		--output text)"
	aws ec2 accept-vpc-peering-connection \
		--vpc-peering-connection-id "${peering_id}" \
		>/dev/null
	cgw_id="$(aws ec2 create-customer-gateway \
		--type ipsec.1 \
		--public-ip 203.0.113.10 \
		--bgp-asn 65000 \
		--query 'CustomerGateway.CustomerGatewayId' \
		--output text)"
	aws ec2 create-vpn-connection \
		--type ipsec.1 \
		--customer-gateway-id "${cgw_id}" \
		--transit-gateway-id "${tgw_id}" \
		--tag-specifications 'ResourceType=vpn-connection,Tags=[{Key=Name,Value=inventory-vpn}]' \
		>/dev/null
	aws ec2 create-vpc-endpoint \
		--vpc-id "${vpc_id}" \
		--service-name "com.amazonaws.${AWS_DEFAULT_REGION}.s3" \
		--vpc-endpoint-type Gateway \
		--tag-specifications 'ResourceType=vpc-endpoint,Tags=[{Key=Name,Value=inventory-endpoint}]' \
		>/dev/null
	aws route53 create-hosted-zone \
		--name inventory.example.com \
		--caller-reference inventory-hosted-zone \
		>/dev/null
}

use_management_credentials

ignore_exists organizations create-organization --feature-set ALL

ignore_exists iam create-open-id-connect-provider \
	--url "${ISSUER}" \
	--client-id-list "${AUDIENCE}" \
	--thumbprint-list "${THUMBPRINT}"

create_audit_role
seed_discovered_assets "${MANAGEMENT_ACCOUNT}"

create_member "Member One" "member-one@example.com" MEMBER_ONE
create_member "Member Two" "member-two@example.com" MEMBER_TWO

seed_compute_and_data
seed_network

printf '\nPaste this role ARN into the connector:\n'
printf '  arn:aws:iam::%s:role/%s\n' "${MANAGEMENT_ACCOUNT}" "${ROLE_NAME}"
printf '\nDiscovered accounts also have:\n'
printf '  %s\n' "${MEMBER_ONE}" "${MEMBER_TWO}"
printf '\nEach account has, in %s:\n' "${AWS_DEFAULT_REGION}"
printf '  an EC2 instance named seed-web\n'
printf '  an RDS database named seed-app\n'
printf '  a CloudFront distribution (caller seed-cdn-<account>)\n'
printf '\nThe management account also has, in us-east-1:\n'
printf '  an S3 bucket named probo-audit\n'
printf '  a Lambda function named probo-audit\n'
printf '  an application load balancer named probo-audit\n'
printf '  a DynamoDB table named probo-audit\n'
printf '  an RDS snapshot named probo-audit\n'
printf '  an RDS subnet group named probo-audit\n'
printf '  an RDS parameter group named probo-audit\n'
printf '  an EKS cluster named probo-audit\n'
printf '  an ECS service named probo-audit\n'
printf '  an API Gateway REST API named probo-audit\n'
printf '  a VPC named inventory-vpc, with one subnet, address, NAT gateway,\n'
printf '  internet gateway, transit gateway, peering, VPN, VPC endpoint,\n'
printf '  and security group\n'
printf 'The hosted zone inventory.example.com has no region.\n'
