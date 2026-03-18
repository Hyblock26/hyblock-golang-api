package mongo

import (
	"context"

	"bitbucket.org/hyblock/go-api/pkg/constants"
	"go.mongodb.org/mongo-driver/bson"
)

func (c *Client) UpdateBucketSize(
	ctx context.Context,
	ticker string,
	lookback string,
	tempBucket float64,
) error {

	collection := c.DB(constants.DBSettings).Collection("products_coin_list")

	filter := bson.M{
		"id": "liquidationHeatmaptool",
	}

	update := bson.M{
		"$set": bson.M{
			"backend_config.bucket_config." + ticker + "." + lookback: tempBucket,
		},
	}

	_, err := collection.UpdateOne(ctx, filter, update)
	return err
}
