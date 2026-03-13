#!/usr/bin/env bash

set -e

echo "Installing dependencies..."

apt-get update
apt-get install -y curl jq git docker.io docker-compose golang

echo "Starting docker..."

service docker start

echo "Cloning challenge repository..."

cd ~
git clone https://github.com/VishalPython1594/hr-asset-escrow-wizard-hlf.git repo

mv repo/challenge ~/challenge

echo "Setting Fabric environment..."

export FABRIC_CFG_PATH=~/challenge/test-network/configtx

# Amazon ECR images (avoids DockerHub rate limits)

export FABRIC_PEER_IMAGE=public.ecr.aws/docker/library/hyperledger/fabric-peer:2.4
export FABRIC_ORDERER_IMAGE=public.ecr.aws/docker/library/hyperledger/fabric-orderer:2.4
export FABRIC_CA_IMAGE=public.ecr.aws/docker/library/hyperledger/fabric-ca:1.5
export FABRIC_TOOLS_IMAGE=public.ecr.aws/docker/library/hyperledger/fabric-tools:2.4

echo "Starting Hyperledger Fabric network..."

cd ~/challenge/test-network

./network.sh up createChannel

echo "Deploying chaincode..."

./network.sh deployCC \
-c mychannel \
-ccn escrowwizardcc \
-ccp ../chaincode \
-ccl go

echo "Setup complete."