package main

import (
	"context"
	"fmt"
	pb "github.com/parag/ecommerce/backend/shared/gen/go/ecommerce/order/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"os"
	"time"
)

func main() {
	conn, err := grpc.NewClient("orders:9094", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	c := pb.NewOrderServiceClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = metadata.AppendToOutgoingContext(ctx, "x-internal-token", os.Getenv("QA_KEY"), "x-user-id", "user_1", "x-roles", "buyer", "x-session-id", "session_qa", "checkout-coupon-bin", "CRASHQA")
	if os.Args[1] == "cancel" {
		_, err = c.CancelOrder(ctx, &pb.CancelOrderRequest{OrderId: os.Args[2], ReasonCode: "Buyer Requested"})
	} else {
		var res *pb.CreateOrderResponse
		res, err = c.CreateOrder(ctx, &pb.CreateOrderRequest{CartId: "cart_1", IdempotencyKey: os.Args[1], ShippingAddress: &pb.AddressSnapshot{RecipientName: "Buyer", Phone: "9999999999", Line1: "Street", City: "Delhi", State: "Delhi", PostalCode: "110001", CountryCode: "IN"}})
		if err == nil {
			fmt.Println(res.GetOrder().GetOrderId())
		}
	}
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
