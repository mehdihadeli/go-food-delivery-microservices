package ordermappings

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	orderaggregate "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	orderreadmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"
	ordervalueobjects "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/valueobjects"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
	grpcOrderService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ConfigureOrdersMappings(m *mapper.Mapper) error {
	for _, configure := range []func(*mapper.Mapper) error{
		configureOrderMappings,
		configureOrderReadMappings,
		configureShopItemMappings,
		configureGrpcOrderMappings,
	} {
		if err := configure(m); err != nil {
			return err
		}
	}

	return nil
}

func configureOrderMappings(m *mapper.Mapper) error {
	// Order -> OrderDto: explicit because the DTO's ID field no longer matches the ID() method by name
	err := mapper.CreateCustomMap[*orderaggregate.Order, *ordersdtosv1.OrderDto](
		m,
		func(order *orderaggregate.Order) *ordersdtosv1.OrderDto {
			if order == nil {
				return nil
			}

			items, err := mapper.Map[[]*ordersdtosv1.ShopItemDto](m, order.ShopItems())
			if err != nil {
				return nil
			}

			return &ordersdtosv1.OrderDto{
				ID:              order.ID(),
				ShopItems:       items,
				AccountEmail:    order.AccountEmail(),
				DeliveryAddress: order.DeliveryAddress(),
				CancelReason:    order.CancelReason(),
				TotalPrice:      order.TotalPrice(),
				DeliveredTime:   order.DeliveredTime(),
				Paid:            order.Paid(),
				Submitted:       order.Submitted(),
				Completed:       order.Completed(),
				Canceled:        order.Canceled(),
				PaymentID:       order.PaymentId(),
				CreatedAt:       order.CreatedAt(),
				UpdatedAt:       order.UpdatedAt(),
				OriginalVersion: order.OriginalVersion(),
			}
		},
	)
	if err != nil {
		return err
	}

	// OrderDto -> Order
	err = mapper.CreateCustomMap[*ordersdtosv1.OrderDto, *orderaggregate.Order](
		m,
		func(orderDto *ordersdtosv1.OrderDto) *orderaggregate.Order {
			items, err := mapper.Map[[]*ordervalueobjects.ShopItem](m, orderDto.ShopItems)
			if err != nil {
				return nil
			}

			order, err := orderaggregate.NewOrder(
				orderDto.ID,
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

	return nil
}

func configureOrderReadMappings(m *mapper.Mapper) error {
	// orderreadmodels.OrderReadModel -> OrderReadDto
	err := mapper.CreateMap[*orderreadmodels.OrderReadModel, *ordersdtosv1.OrderReadDto](m)
	if err != nil {
		return err
	}

	// OrderReadDto -> grpcOrderService.OrderReadModel
	// custom filed map not support yet like ForMember so we have to create a custom map because of some timestamp fields map to time.Time
	err = mapper.CreateCustomMap[*ordersdtosv1.OrderReadDto, *grpcOrderService.OrderReadModel](
		m,
		func(orderReadDto *ordersdtosv1.OrderReadDto) *grpcOrderService.OrderReadModel {
			if orderReadDto == nil {
				return nil
			}

			items, err := mapper.Map[[]*grpcOrderService.ShopItemReadModel](m, orderReadDto.ShopItems)
			if err != nil {
				return nil
			}

			return &grpcOrderService.OrderReadModel{
				Id:              orderReadDto.ID,
				OrderId:         orderReadDto.OrderID,
				PaymentId:       orderReadDto.PaymentID,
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

	return nil
}

func configureShopItemMappings(m *mapper.Mapper) error {
	// ShopItemReadDto -> grpcOrderService.ShopItemReadModel
	err := mapper.CreateMap[*ordersdtosv1.ShopItemReadDto, *grpcOrderService.ShopItemReadModel](m)
	if err != nil {
		return err
	}

	// ShopItem -> ShopItemDto
	err = mapper.CreateMap[*ordervalueobjects.ShopItem, *ordersdtosv1.ShopItemDto](m)
	if err != nil {
		return err
	}

	// ShopItemDto -> ShopItem
	err = mapper.CreateCustomMap[*ordersdtosv1.ShopItemDto, *ordervalueobjects.ShopItem](
		m,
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
	err = mapper.CreateMap[*ordersdtosv1.ShopItemDto, *orderreadmodels.ShopItemReadModel](m)
	if err != nil {
		return err
	}

	// orderreadmodels.ShopItemReadModel -> ShopItemReadDto
	err = mapper.CreateMap[*orderreadmodels.ShopItemReadModel, *ordersdtosv1.ShopItemReadDto](m)
	if err != nil {
		return err
	}

	// ordervalueobjects.ShopItem -> grpcOrderService.ShopItem
	err = mapper.CreateCustomMap[*ordervalueobjects.ShopItem, *grpcOrderService.ShopItem](
		m,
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
		m,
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
	err = mapper.CreateMap[*grpcOrderService.ShopItem, *ordersdtosv1.ShopItemDto](m)
	if err != nil {
		return err
	}

	return nil
}

func configureGrpcOrderMappings(m *mapper.Mapper) error {
	// orderaggregate.Order -> grpcOrderService.Order
	err := mapper.CreateCustomMap[*orderaggregate.Order, *grpcOrderService.Order](
		m,
		func(order *orderaggregate.Order) *grpcOrderService.Order {
			items, err := mapper.Map[[]*grpcOrderService.ShopItem](m, order.ShopItems())
			if err != nil {
				return nil
			}

			return &grpcOrderService.Order{
				OrderId:         order.ID().String(),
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
		m,
		func(orders *utils.ListResult[*ordersdtosv1.OrderReadDto]) *grpcOrderService.GetOrdersRes {
			o, err := mapper.Map[[]*grpcOrderService.OrderReadModel](m, orders.Items)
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
