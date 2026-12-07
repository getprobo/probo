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
# CloudFront distribution per account. Those are the kinds discovery
# already lists, so a sync of a seeded account upserts them. Run it, do
# not source it:
#
#   ./contrib/fakecloud-seed.sh http://localhost:8080/federation/<organization-id>
#
# The issuer is the URL on the AWS connect page. The subject defaults to
# its last path segment. fakecloud keeps this state in memory, so run it
# again after make stack-down. A second run keeps the organization and
# does not add another instance, database, or distribution. The database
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
	*AlreadyInOrganizationException*|*EntityAlreadyExists*|*DBInstanceAlreadyExists*|*DistributionAlreadyExists*)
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

printf '\nPaste this role ARN into the connector:\n'
printf '  arn:aws:iam::%s:role/%s\n' "${MANAGEMENT_ACCOUNT}" "${ROLE_NAME}"
printf '\nDiscovered accounts also have:\n'
printf '  %s\n' "${MEMBER_ONE}" "${MEMBER_TWO}"
printf '\nEach account has, in %s:\n' "${AWS_DEFAULT_REGION}"
printf '  an EC2 instance named seed-web\n'
printf '  an RDS database named seed-app\n'
printf '  a CloudFront distribution (caller seed-cdn-<account>)\n'
