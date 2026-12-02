package ordermappings

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/valueobjects"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
	grpcOrderService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func ConfigureOrdersMappings() error {
	// Order -> OrderDto
	err := mapper.CreateMap[*orderaggregate.Order, *ordersdtosv1.OrderDto]()
	if err != nil {
		return err
	}

	// OrderDto -> Order
	err = mapper.CreateCustomMap[*ordersdtosv1.OrderDto, *orderaggregate.Order](
		func(orderDto *ordersdtosv1.OrderDto) *orderaggregate.Order {
			items, err := mapper.Map[[]*ordervalueobjects.ShopItem](orderDto.ShopItems)
			if err != nil {
				return nil
			}

			//payment, err := mapper.Map[*entities.Payment](orderDto.Payment)
			//if err != nil {
			//	return nil
			//}

			order, err := orderaggregate.NewOrder(
				orderDto.Id,
				items,
				orderDto.AccountEmail,
				orderDto.DeliveryAddress,
				orderDto.DeliveredTime,
				orderDto.CreatedAt,
			)
			if err != nil {
				return nil
			}

			return order
		},
	)
	if err != nil {
		return err
	}

	// orderreadmodels.OrderReadModel -> OrderReadDto
	err = mapper.CreateMap[*orderreadmodels.OrderReadModel, *ordersdtosv1.OrderReadDto]()
	if err != nil {
		return err
	}

	// OrderReadDto -> grpcOrderService.OrderReadModel
	// custom filed map not support yet like ForMember so we have to create a custom map because of some timestamp fields map to time.Time
	err = mapper.CreateCustomMap[*ordersdtosv1.OrderReadDto, *grpcOrderService.OrderReadModel](
		func(orderReadDto *ordersdtosv1.OrderReadDto) *grpcOrderService.OrderReadModel {
			if orderReadDto == nil {
				return nil
			}
			items, err := mapper.Map[[]*grpcOrderService.ShopItemReadModel](orderReadDto.ShopItems)
			if err != nil {
				return nil
			}

			return &grpcOrderService.OrderReadModel{
				Id:              orderReadDto.Id,
				OrderId:         orderReadDto.OrderId,
				PaymentId:       orderReadDto.PaymentId,
				DeliveredTime:   timestamppb.New(orderReadDto.DeliveredTime),
				TotalPrice:      orderReadDto.TotalPrice,
				DeliveryAddress: orderReadDto.DeliveryAddress,
				AccountEmail:    orderReadDto.AccountEmail,
				Canceled:        orderReadDto.Canceled,
				Completed:       orderReadDto.Completed,
				Paid:            orderReadDto.Paid,
				Submitted:       orderReadDto.Submitted,
				CancelReason:    orderReadDto.CancelReason,
				ShopItems:       items,
				CreatedAt:       timestamppb.New(orderReadDto.CreatedAt),
				UpdatedAt:       timestamppb.New(orderReadDto.UpdatedAt),
			}
		},
	)
	if err != nil {
		return err
	}

	// ShopItemReadDto -> grpcOrderService.ShopItemReadModel
	err = mapper.CreateMap[*ordersdtosv1.ShopItemReadDto, *grpcOrderService.ShopItemReadModel]()
	if err != nil {
		return err
	}

	// ShopItem -> ShopItemDto
	err = mapper.CreateMap[*ordervalueobjects.ShopItem, *ordersdtosv1.ShopItemDto]()
	if err != nil {
		return err
	}

	// ShopItemDto -> ShopItem
	err = mapper.CreateCustomMap[*ordersdtosv1.ShopItemDto, *ordervalueobjects.ShopItem](
		func(src *ordersdtosv1.ShopItemDto) *ordervalueobjects.ShopItem {
			return ordervalueobjects.CreateNewShopItem(
				src.Title,
				src.Description,
				src.Quantity,
				src.Price,
			)
		},
	)
	if err != nil {
		return err
	}

	// ShopItemDto -> orderreadmodels.ShopItemReadModel
	err = mapper.CreateMap[*ordersdtosv1.ShopItemDto, *orderreadmodels.ShopItemReadModel]()
	if err != nil {
		return err
	}

	// orderreadmodels.ShopItemReadModel -> ShopItemReadDto
	err = mapper.CreateMap[*orderreadmodels.ShopItemReadModel, *ordersdtosv1.ShopItemReadDto]()
	if err != nil {
		return err
	}

	// ordervalueobjects.ShopItem -> grpcOrderService.ShopItem
	err = mapper.CreateCustomMap[*ordervalueobjects.ShopItem, *grpcOrderService.ShopItem](
		func(src *ordervalueobjects.ShopItem) *grpcOrderService.ShopItem {
			return &grpcOrderService.ShopItem{
				Title:       src.Title(),
				Description: src.Description(),
				Quantity:    src.Quantity(),
				Price:       src.Price(),
			}
		},
	)
	if err != nil {
		return err
	}

	// grpcOrderService.ShopItem -> ordervalueobjects.ShopItem
	err = mapper.CreateCustomMap[*grpcOrderService.ShopItem, *ordervalueobjects.ShopItem](
		func(src *grpcOrderService.ShopItem) *ordervalueobjects.ShopItem {
			return ordervalueobjects.CreateNewShopItem(
				src.Title,
				src.Description,
				src.Quantity,
				src.Price,
			)
		},
	)
	if err != nil {
		return err
	}

	// grpcOrderService.ShopItem -> ShopItemDto
	err = mapper.CreateMap[*grpcOrderService.ShopItem, *ordersdtosv1.ShopItemDto]()
	if err != nil {
		return err
	}

	// orderaggregate.Order -> grpcOrderService.Order
	err = mapper.CreateCustomMap[*orderaggregate.Order, *grpcOrderService.Order](
		func(order *orderaggregate.Order) *grpcOrderService.Order {
			items, err := mapper.Map[[]*grpcOrderService.ShopItem](order.ShopItems())
			if err != nil {
				return nil
			}

			return &grpcOrderService.Order{
				OrderId:         order.Id().String(),
				DeliveryAddress: order.DeliveryAddress(),
				DeliveredTime:   timestamppb.New(order.DeliveredTime()),
				AccountEmail:    order.AccountEmail(),
				Canceled:        order.Canceled(),
				Completed:       order.Completed(),
				Paid:            order.Paid(),
				CancelReason:    order.CancelReason(),
				Submitted:       order.Submitted(),
				TotalPrice:      order.TotalPrice(),
				CreatedAt:       timestamppb.New(order.CreatedAt()),
				UpdatedAt:       timestamppb.New(order.UpdatedAt()),
				ShopItems:       items,
				PaymentId:       order.PaymentId().String(),
			}
		},
	)
	if err != nil {
		return err
	}

	err = mapper.CreateCustomMap[*utils.ListResult[*ordersdtosv1.OrderReadDto], *grpcOrderService.GetOrdersRes](
		func(orders *utils.ListResult[*ordersdtosv1.OrderReadDto]) *grpcOrderService.GetOrdersRes {
			o, err := mapper.Map[[]*grpcOrderService.OrderReadModel](orders.Items)
			if err != nil {
				return nil
			}
			return &grpcOrderService.GetOrdersRes{
				Pagination: &grpcOrderService.Pagination{
					Size:       int32(orders.Size),
					Page:       int32(orders.Page),
					TotalItems: orders.TotalItems,
					TotalPages: int32(orders.TotalPage),
				},
				Orders: o,
			}
		},
	)
	if err != nil {
		return err
	}

	return nil
}
