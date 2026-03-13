# Asset Escrow Release System in Hyperledger Fabric

## Problem Overview

You are building a **secure escrow management system** on a blockchain network using **Hyperledger Fabric**.

In this system, assets can be temporarily locked in escrow during a transaction between a seller and a buyer. Once the payment condition is satisfied, the escrow can be released and the asset ownership is transferred to the buyer.

Your task is to implement the smart contract logic that manages this escrow workflow.

---

## Smart Contract Requirements

You must implement the following chaincode functions in:

```
challenge/chaincode/escrow_contract.go
```

---

### RegisterAsset(assetID, owner, value)

Registers a new asset on the blockchain ledger.

Parameters:

* `assetID` – Unique identifier of the asset
* `owner` – Owner name
* `value` – Asset value

Behavior:

* Creates a new asset record.
* The asset status should be set to **CREATED**.
* If the asset already exists, return an error.

---

### CreateEscrow(assetID, buyer)

Places an existing asset into escrow.

Parameters:

* `assetID` – Asset identifier
* `buyer` – Buyer name

Behavior:

* Changes asset status to **ESCROW**.
* Stores the buyer information.
* If the asset does not exist, return an error.
* If the asset is already in escrow, return an error.

---

### ReleaseEscrow(assetID)

Releases the escrow and transfers asset ownership.

Parameters:

* `assetID` – Asset identifier

Behavior:

* Transfers ownership to the buyer.
* Updates asset status to **TRANSFERRED**.
* If the asset is not currently in escrow, return an error.

---

### GetAsset(assetID)

Retrieves the asset details from the blockchain ledger.

Parameters:

* `assetID` – Asset identifier

Behavior:

* Returns the stored asset object.
* If the asset does not exist, return an error.

---

## Asset Structure

The ledger should store assets in the following format:

```json
{
 "ID": "asset900",
 "Owner": "Alice",
 "Value": "5000",
 "Status": "CREATED",
 "Buyer": ""
}
```

Possible **Status values**:

* `CREATED`
* `ESCROW`
* `TRANSFERRED`

---

## Testing Workflow

The system will automatically execute the following steps during evaluation.

### Step 1 — Register Asset

```
assetID: asset900
owner: Alice
value: 5000
```

---

### Step 2 — Create Escrow

```
buyer: Bob
```

---

### Step 3 — Release Escrow

The escrow is released and ownership is transferred to **Bob**.

---

### Step 4 — Query Asset

```
GetAsset(asset900)
```

Expected result:

```
Owner: Bob
Status: TRANSFERRED
```

---

## Development Environment

The environment already contains a running **Hyperledger Fabric test network** with:

* Org1 peer
* Org2 peer
* Channel `mychannel`
* Running orderer service

The chaincode is deployed automatically before testing.

---

## Files Provided

```
challenge/
  ├── chaincode
  │   ├── main.go
  │   ├── go.mod
  │   └── escrow_contract.go  <-- Implement logic here
  │
  └── test-network
```

You only need to modify:

```
challenge/chaincode/escrow_contract.go
```

---

## Submission

Your implementation will be automatically tested by executing blockchain transactions against the deployed smart contract.

Ensure that all functions behave according to the specifications described above.
