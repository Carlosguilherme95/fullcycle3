package handlers

import (
	"fullcycle3/backend/internal/models"
	"fullcycle3/backend/internal/service"

	"github.com/graphql-go/graphql"
)

// GraphQLHandler handler para GraphQL
type GraphQLHandler struct {
	orderService service.OrderService
	schema       graphql.Schema
}

// NewGraphQLHandler cria uma nova instância do handler GraphQL
func NewGraphQLHandler(orderService service.OrderService) (*GraphQLHandler, error) {
	handler := &GraphQLHandler{
		orderService: orderService,
	}

	schema, err := handler.createSchema()
	if err != nil {
		return nil, err
	}

	handler.schema = schema
	return handler, nil
}

// GetSchema retorna o schema GraphQL
func (h *GraphQLHandler) GetSchema() graphql.Schema {
	return h.schema
}

// createSchema cria o schema GraphQL
func (h *GraphQLHandler) createSchema() (graphql.Schema, error) {
	// Tipo Order
	orderType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Order",
		Fields: graphql.Fields{
			"id": &graphql.Field{
				Type: graphql.String,
			},
			"customer_name": &graphql.Field{
				Type: graphql.String,
			},
			"product_name": &graphql.Field{
				Type: graphql.String,
			},
			"quantity": &graphql.Field{
				Type: graphql.Int,
			},
			"total_price": &graphql.Field{
				Type: graphql.Float,
			},
			"status": &graphql.Field{
				Type: graphql.String,
			},
			"created_at": &graphql.Field{
				Type: graphql.String,
			},
			"updated_at": &graphql.Field{
				Type: graphql.String,
			},
		},
	})

	// Input para criar order
	createOrderInput := graphql.NewInputObject(graphql.InputObjectConfig{
		Name: "CreateOrderInput",
		Fields: graphql.InputObjectConfigFieldMap{
			"customer_name": &graphql.InputObjectFieldConfig{
				Type: graphql.NewNonNull(graphql.String),
			},
			"product_name": &graphql.InputObjectFieldConfig{
				Type: graphql.NewNonNull(graphql.String),
			},
			"quantity": &graphql.InputObjectFieldConfig{
				Type: graphql.NewNonNull(graphql.Int),
			},
			"total_price": &graphql.InputObjectFieldConfig{
				Type: graphql.NewNonNull(graphql.Float),
			},
			"status": &graphql.InputObjectFieldConfig{
				Type: graphql.NewNonNull(graphql.String),
			},
		},
	})

	// Tipo para resposta de listagem
	listOrdersResponseType := graphql.NewObject(graphql.ObjectConfig{
		Name: "ListOrdersResponse",
		Fields: graphql.Fields{
			"count": &graphql.Field{
				Type: graphql.Int,
			},
			"orders": &graphql.Field{
				Type: graphql.NewList(orderType),
			},
		},
	})

	// Query para listar orders
	listOrdersQuery := &graphql.Field{
		Type: listOrdersResponseType,
		Resolve: func(p graphql.ResolveParams) (interface{}, error) {
			orders, err := h.orderService.ListOrders()
			if err != nil {
				return nil, err
			}
			return map[string]interface{}{
				"count":  len(orders),
				"orders": orders,
			}, nil
		},
	}

	// Mutation para criar order
	createOrderMutation := &graphql.Field{
		Type: orderType,
		Args: graphql.FieldConfigArgument{
			"input": &graphql.ArgumentConfig{
				Type: graphql.NewNonNull(createOrderInput),
			},
		},
		Resolve: func(p graphql.ResolveParams) (interface{}, error) {
			input := p.Args["input"].(map[string]interface{})

			req := models.CreateOrderRequest{
				CustomerName: input["customer_name"].(string),
				ProductName:  input["product_name"].(string),
				Quantity:     input["quantity"].(int),
				TotalPrice:   input["total_price"].(float64),
				Status:       input["status"].(string),
			}

			order, err := h.orderService.CreateOrder(req)
			if err != nil {
				return nil, err
			}

			return order, nil
		},
	}

	// Schema
	schemaConfig := graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"listOrders": listOrdersQuery,
			},
		}),
		Mutation: graphql.NewObject(graphql.ObjectConfig{
			Name: "Mutation",
			Fields: graphql.Fields{
				"createOrder": createOrderMutation,
			},
		}),
	}

	return graphql.NewSchema(schemaConfig)
}
