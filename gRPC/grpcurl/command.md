```sh
*********************
## The command below need a reflection API
grpcurl -plaintext localhost:50051 list
## Get the output above and replace package and service
grpcurl -plaintext localhost:50051 list <package>.<Service>
grpcurl -plaintext localhost:50051 list calculator.Calculator
grpcurl -plaintext localhost:50051 describe calculator.Calculator
*********************
```

```sh
*********************
grpcurl -cert cert.pem -key key.pem -insecure -d '{"a":1, "b":2}' localhost:50051 calculator.CalculateService/Add

grpcurl -cert cert.pem -key key.pem -insecure \
  -H "authorization: value1" \
  -H "key2: value2" \
  -d '{"a":1, "b":2}' \
  localhost:50051 calculator.CalculateService/Add

grpcurl -v -cert cert.pem -key key.pem -insecure \
  -H "authorization: value1" \
  -H "key2: value2" \
  -d '{"a":1, "b":2}' \
  localhost:50051 calculator.CalculateService/Add

*********************
```
