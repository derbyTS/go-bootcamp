# Installation

```sh
*******************
go env GOPATH
cd $(go env GOPATH)
mkdir -p "$(go env GOPATH)/src/github.com/envoyproxy"
git clone https://github.com/envoyproxy/protoc-gen-validate "$(go env GOPATH)/src/github.com/envoyproxy/protoc-gen-validate"
*******************
```

1. After cloning:
   open the `GOPATH/src/github.com/envoyproxy/protoc-gen-validate/module/validate.go`
2. Update the code below

```go
	} else if langParamValue != "" { // From this
	} else if langParamValue != "" && langParamValue != lang { //To this
```

3. Do the command below

```sh
cd `GOPATH/src/github.com/envoyproxy/protoc-gen-validate`
go install .
```

4. Validate the protoc-gen-validate in

```sh
cd `GOPATH/bin/
ls
```

# To use

1. Copy the validate.proto

```sh
cp ~/go/src/github.com/envoyproxy/protoc-gen-validate/validate/validate.proto proto/validate/validate.proto                                       ─╯
```

2. protoc command with validate

```sh
protoc -I=proto --go_out=. --go-grpc_out=. --validate_out=lang=go:. main.proto
```

3. To resolve an error in main.pb.go

```sh
go get github.com/envoyproxy/protoc-gen-validate/validate
```
