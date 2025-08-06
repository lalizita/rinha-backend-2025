#!/bin/bash

curl -v -X POST http://localhost:8084/payments \
         -H "Content-Type: application/json" \
         -d '{
                "correlationId": "4a7901b8-7d26-4d9d-aa19-4dc1c7cf60b3",
                "amount": 19.90
            }'
