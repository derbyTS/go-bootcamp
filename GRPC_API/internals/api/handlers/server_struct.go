// Package handlers
package handlers

import pb "grpcapi/proto/gen"

type Server struct {
	pb.UnimplementedExecsServiceServer
	pb.UnimplementedTeachersServiceServer
	pb.UnimplementedStudentsServiceServer
}
