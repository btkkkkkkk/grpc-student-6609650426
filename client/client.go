package main

import (
    "context"
    "log"
    "time"

    pb "grpc-student/studentpb"

    "google.golang.org/grpc"
)

func main() {
    conn, err := grpc.Dial("127.0.0.1:50051", grpc.WithInsecure())
    if err != nil {
        log.Fatalf("Could not connect: %v", err)
    }
    defer conn.Close()

    client := pb.NewStudentServiceClient(conn)

    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()

    // ---------------------------------------------------
    // ทดสอบ GetStudent (Task 2: แสดง Phone)
    // ---------------------------------------------------
    res, err := client.GetStudent(ctx, &pb.StudentRequest{
        Id: 101,
    })

    if err != nil {
        log.Fatalf("Error calling GetStudent: %v", err)
    }

    log.Printf("--- Single Student Info ---")
    log.Printf("ID: %d", res.Id)
    log.Printf("Name: %s", res.Name)
    log.Printf("Major: %s", res.Major)
    log.Printf("Email: %s", res.Email)
    log.Printf("Phone: %s", res.Phone) // แสดงผล Phone
    log.Println("---------------------------")

    // ---------------------------------------------------
    // ทดสอบ ListStudents (Task 1)
    // ---------------------------------------------------
    listRes, err := client.ListStudents(ctx, &pb.Empty{})
    if err != nil {
        log.Fatalf("Error calling ListStudents: %v", err)
    }

    log.Printf("--- All Students List ---")
    for _, student := range listRes.Student {
        log.Printf("ID: %d | Name: %s | Major: %s | Email: %s | Phone: %s",
            student.Id, student.Name, student.Major, student.Email, student.Phone)
    }
}