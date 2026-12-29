```sh
protoc --go_out=. --go-grpc_out=. proto/main.proto
go get google.golang.org/grpc
openssl req -x509 -newkey rsa:2048 -nodes \
  -keyout key.pem -out cert.pem -days 365 \
  -config openssl.cnf -extensions req_ext

openssl x509 -in cert.pem -noout -text | grep -A1 "Subject Alternative Name"
protoc -I=proto --go_out=. --go-grpc_out=. proto/main.proto proto/greeter.proto
protoc -I=proto --go_out=. --go-grpc_out=. proto/main.proto proto/greeter.proto proto/farewell/farewell.proto

```
