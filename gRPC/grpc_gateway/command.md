````sh
#Install the protoc-gen-grpc-gateway first
go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
cd `GOPATH/bin`



```bash
#Add the annotations and http.proto
cd proto/google/api/
curl -o annotations.proto https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/annotations.proto
curl -o http.proto https://raw.githubusercontent.com/googleapis/googleapis/master/google/api/http.proto
```

```sh
#Generate the file from proto with protoc-gen-grpc-gateway
protoc -I=proto --go_out=. --go-grpc_out=. --grpc-gateway_out=. --validate_out=lang=go:. main.proto
````

```sh
#Fix the issue in main.pb*
go get github.com/grpc-ecosystem/grpc-gateway/v2/utilities@latest
go get github.com/grpc-ecosystem/grpc-gateway/v2/runtime@latest
```

```bash
curl -v -k --cert cert.pem --key key.pem --location 'https://localhost:8080/v1/greet' \
--header 'Content-Type: application/json' \
--data '{
    "name": "Johnny"
}'

```
