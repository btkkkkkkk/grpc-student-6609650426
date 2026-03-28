package main

import (
    "context"
    "log"
    "net"

    pb "grpc-student/studentpb"

    "google.golang.org/grpc"
)

type server struct {
    pb.UnimplementedStudentServiceServer
}

// ฟังก์ชันเดิมที่เพิ่ม Phone (Task 2)
func (s *server) GetStudent(ctx context.Context, req *pb.StudentRequest) (*pb.StudentResponse, error) {
    log.Printf("Received request for student ID: %d", req.Id)

    // Mock data
    return &pb.StudentResponse{
        Id:    req.Id,
        Name:  "Alice Johnson",
        Major: "Computer Science",
        Email: "alice@university.com",
        Phone: "081-234-5678", // เพิ่มข้อมูล Phone
    }, nil
}

// [Task 1] ฟังก์ชันใหม่สำหรับ ListStudents
func (s *server) ListStudents(ctx context.Context, req *pb.Empty) (*pb.StudentListResponse, error) {
    log.Printf("Received request to list all students")

    // สร้าง Mock data เป็น Array ของนักศึกษา
    students := []*pb.StudentResponse{
        {
            Id:    101,
            Name:  "Alice Johnson",
            Major: "Computer Science",
            Email: "alice@university.com",
            Phone: "081-234-5678",
        },
        {
            Id:    102,
            Name:  "Bob Smith",
            Major: "Engineering",
            Email: "bob@university.com",
            Phone: "089-876-5432",
        },
    }

    return &pb.StudentListResponse{
        Student: students,
    }, nil
}

func main() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatalf("Failed to listen: %v", err)
    }

    grpcServer := grpc.NewServer()

    pb.RegisterStudentServiceServer(grpcServer, &server{})

    log.Println("gRPC Server running on port 50051")
    if err := grpcServer.Serve(lis); err != nil {
        log.Fatalf("Failed to serve: %v", err)
    }
}