# 📡 API Reference

## Base URL

```
http://localhost:8080/api/v1
```

## Health Check

### GET /health

Vérifier l'état du système.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2026-05-17T10:30:00Z",
  "services": {
    "cosmos": "up",
    "solana": "up",
    "avalanche": "up"
  }
}
```

## Transfers

### POST /transfer

Initier un transfert cross-chain.

**Request:**
```json
{
  "source_chain": "cosmos",
  "destination_chain": "solana",
  "amount": "1000",
  "recipient_address": "...",
  "token_symbol": "ATOM"
}
```

**Response:**
```json
{
  "transaction_id": "tx_123456789",
  "status": "pending",
  "timestamp": "2026-05-17T10:30:00Z"
}
```

### GET /transfer/{id}

Obtenir le statut d'un transfert.

**Response:**
```json
{
  "transaction_id": "tx_123456789",
  "status": "confirmed",
  "source_chain": "cosmos",
  "destination_chain": "solana",
  "amount": "1000",
  "recipient": "...",
  "timestamp": "2026-05-17T10:30:00Z"
}
```

## Status

### GET /status/cosmos

Statut de Cosmos Hub.

### GET /status/solana

Statut de Solana.

### GET /status/avalanche

Statut d'Avalanche.

## Statistics

### GET /stats

Statistiques globales du système.

### GET /stats/bridges

Statistiques des bridges.
