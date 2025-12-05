for i in {1..10}; do
  curl -X POST http://localhost:8080/api/calculate \
    -H "Content-Type: application/json" \
    -d '{"items": 500000, "pack_sizes": [23, 31, 53]}' &
done
wait
