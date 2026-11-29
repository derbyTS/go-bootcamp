## First command

```sh
protoc --go_out=. main.proto #First sample command where proto in in parent directory
protoc --go_out=. ./proto/main.proto
protoc -I=proto --go_out=. proto/main.proto proto/user/user.proto proto/order.proto
protoc -I=proto --go_out=. proto/main.proto proto/user/user.proto proto/order.proto #The "-I" flag is to resolved import
```
