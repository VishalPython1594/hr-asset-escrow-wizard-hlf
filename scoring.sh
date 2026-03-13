#!/usr/bin/env bash

cd ~/challenge/test-network

source ./scripts/setOrgPeerContext.sh 1

peer chaincode invoke -C mychannel -n escrowwizardcc \
-c '{"Args":["RegisterAsset","asset900","Alice","5000"]}' > /dev/null 2>&1

sleep 3

peer chaincode invoke -C mychannel -n escrowwizardcc \
-c '{"Args":["CreateEscrow","asset900","Bob"]}' > /dev/null 2>&1

sleep 3

peer chaincode invoke -C mychannel -n escrowwizardcc \
-c '{"Args":["ReleaseEscrow","asset900"]}' > /dev/null 2>&1

sleep 3

peer chaincode query -C mychannel -n escrowwizardcc \
-c '{"Args":["GetAsset","asset900"]}' > result.txt

if grep -q "TRANSFERRED" result.txt && grep -q "Bob" result.txt; then
 echo "PASS"
 exit 0
else
 echo "FAIL"
 exit 1
fi