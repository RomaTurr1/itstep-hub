package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ChatMessage struct {
	ID         string    `bson:"_id,omitempty" json:"id"`
	SenderID   uint      `bson:"senderId" json:"senderId"`
	ReceiverID uint      `bson:"receiverId" json:"receiverId"`
	Content    string    `bson:"content" json:"content"`
	CreatedAt  time.Time `bson:"createdAt" json:"createdAt"`
}

type MongoRepository struct {
	client   *mongo.Client
	database string
	enabled  bool
}

func NewMongo(uri, dbName string) (*MongoRepository, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return &MongoRepository{enabled: false}, nil
	}
	if err := client.Ping(ctx, nil); err != nil {
		_ = client.Disconnect(ctx)
		return &MongoRepository{enabled: false}, nil
	}
	return &MongoRepository{client: client, database: dbName, enabled: true}, nil
}

func (m *MongoRepository) Enabled() bool { return m.enabled }

func (m *MongoRepository) messages() *mongo.Collection {
	return m.client.Database(m.database).Collection("messages")
}

func (m *MongoRepository) SaveMessage(msg *ChatMessage) error {
	if !m.enabled {
		return nil
	}
	msg.CreatedAt = time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := m.messages().InsertOne(ctx, msg)
	return err
}

func (m *MongoRepository) GetConversation(userA, userB uint, limit int64) ([]ChatMessage, error) {
	if !m.enabled {
		return []ChatMessage{}, nil
	}
	if limit == 0 {
		limit = 100
	}
	filter := bson.M{
		"$or": []bson.M{
			{"senderId": userA, "receiverId": userB},
			{"senderId": userB, "receiverId": userA},
		},
	}
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}).SetLimit(limit)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cur, err := m.messages().Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	var msgs []ChatMessage
	if err := cur.All(ctx, &msgs); err != nil {
		return nil, err
	}
	return msgs, nil
}

func (m *MongoRepository) ListConversations(userID uint) ([]uint, error) {
	if !m.enabled {
		return []uint{}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"$or": []bson.M{
			{"senderId": userID},
			{"receiverId": userID},
		}}}},
		{{Key: "$project", Value: bson.M{
			"peer": bson.M{
				"$cond": bson.A{
					bson.M{"$eq": []interface{}{"$senderId", userID}},
					"$receiverId",
					"$senderId",
				},
			},
		}}},
		{{Key: "$group", Value: bson.M{"_id": "$peer"}}},
	}
	cur, err := m.messages().Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	var results []struct {
		ID uint `bson:"_id"`
	}
	if err := cur.All(ctx, &results); err != nil {
		return nil, err
	}
	peers := make([]uint, 0, len(results))
	for _, r := range results {
		peers = append(peers, r.ID)
	}
	return peers, nil
}
