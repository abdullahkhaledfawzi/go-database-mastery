package main

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, _ := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	defer client.Disconnect(ctx)

	_ = client.Ping(ctx, nil)

	db := client.Database("godb")
	posts := db.Collection("posts")

	// Seed sample data
	posts.InsertMany(ctx, []interface{}{
		bson.M{"title": "Go Basics", "author": "Alice", "views": 150, "tags": []string{"go", "beginner"}},
		bson.M{"title": "Go Concurrency", "author": "Alice", "views": 300, "tags": []string{"go", "advanced"}},
		bson.M{"title": "MongoDB Intro", "author": "Bob", "views": 200, "tags": []string{"mongo", "beginner"}},
		bson.M{"title": "Go + MongoDB", "author": "Charlie", "views": 400, "tags": []string{"go", "mongo"}},
		bson.M{"title": "Advanced Go", "author": "Bob", "views": 250, "tags": []string{"go", "advanced"}},
	})

	fmt.Println("=== $match ===")

	// $match filters documents — similar to Find
	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"views": bson.M{"$gte": 200}}}},
	}

	cursor, _ := posts.Aggregate(ctx, pipeline)
	var matched []bson.M
	_ = cursor.All(ctx, &matched)
	fmt.Printf("Posts with >= 200 views: %d\n", len(matched))

	fmt.Println("\n=== $group with $sum, $avg, $min, $max ===")

	// Group by author and compute aggregations
	pipeline = mongo.Pipeline{
		{{Key: "$group", Value: bson.M{
			"_id":       "$author",
			"totalViews": bson.M{"$sum": "$views"},
			"avgViews":  bson.M{"$avg": "$views"},
			"minViews":  bson.M{"$min": "$views"},
			"maxViews":  bson.M{"$max": "$views"},
			"postCount": bson.M{"$sum": 1},
		}}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var groups []bson.M
	_ = cursor.All(ctx, &groups)

	fmt.Println("Author statistics:")
	for _, g := range groups {
		fmt.Printf("  %v: posts=%v totalViews=%v avg=%.0f min=%v max=%v\n",
			g["_id"], g["postCount"], g["totalViews"], g["avgViews"], g["minViews"], g["maxViews"])
	}

	fmt.Println("\n=== $project ===")

	// $project reshapes documents (like SELECT in SQL)
	pipeline = mongo.Pipeline{
		{{Key: "$project", Value: bson.M{
			"title":      1,
			"author":     1,
			"views":      1,
			"isPopular":  bson.M{"$gte": []interface{}{"$views", 300}},
			"_id":        0,
		}}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var projected []bson.M
	_ = cursor.All(ctx, &projected)

	fmt.Println("Projected with isPopular flag:")
	for _, p := range projected {
		fmt.Printf("  %v by %v — views: %v, popular: %v\n",
			p["title"], p["author"], p["views"], p["isPopular"])
	}

	fmt.Println("\n=== $sort ===")

	// Sort results by a field
	pipeline = mongo.Pipeline{
		{{Key: "$sort", Value: bson.D{{Key: "views", Value: -1}}}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var sorted []bson.M
	_ = cursor.All(ctx, &sorted)

	fmt.Println("Posts sorted by views (desc):")
	for _, s := range sorted {
		fmt.Printf("  %v: %v views\n", s["title"], s["views"])
	}

	fmt.Println("\n=== $limit ===")

	pipeline = mongo.Pipeline{
		{{Key: "$sort", Value: bson.D{{Key: "views", Value: -1}}}},
		{{Key: "$limit", Value: 2}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var limited []bson.M
	_ = cursor.All(ctx, &limited)

	fmt.Println("Top 2 posts:")
	for _, l := range limited {
		fmt.Printf("  %v: %v views\n", l["title"], l["views"])
	}

	fmt.Println("\n=== $unwind ===")

	// $unwind flattens array fields into separate documents
	pipeline = mongo.Pipeline{
		{{Key: "$unwind", Value: "$tags"}},
		{{Key: "$group", Value: bson.M{
			"_id":      "$tags",
			"count":    bson.M{"$sum": 1},
			"examples": bson.M{"$push": "$title"},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}}}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var tagGroups []bson.M
	_ = cursor.All(ctx, &tagGroups)

	fmt.Println("Posts per tag:")
	for _, tg := range tagGroups {
		fmt.Printf("  #%v: %v posts — %v\n", tg["_id"], tg["count"], tg["examples"])
	}

	fmt.Println("\n=== $addFields ===")

	// $addFields adds computed fields to documents
	pipeline = mongo.Pipeline{
		{{Key: "$addFields", Value: bson.M{
			"viewsInK": bson.M{"$divide": []interface{}{"$views", 1000}},
			"category": bson.M{
				"$switch": bson.M{
					"branches": []bson.M{
						{"case": bson.M{"$gte": []interface{}{"$views", 300}}, "then": "popular"},
						{"case": bson.M{"$gte": []interface{}{"$views", 200}}, "then": "moderate"},
					},
					"default": "niche",
				},
			},
		}}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var withFields []bson.M
	_ = cursor.All(ctx, &withFields)

	fmt.Println("Posts with computed fields:")
	for _, f := range withFields {
		fmt.Printf("  %v: %.1fK views — %v\n", f["title"], f["viewsInK"], f["category"])
	}

	fmt.Println("\n=== $lookup (left outer join) ===")

	// Create a second collection for the join example
	authors := db.Collection("authors")
	authors.InsertMany(ctx, []interface{}{
		bson.M{"_id": "Alice", "email": "alice@example.com"},
		bson.M{"_id": "Bob", "email": "bob@example.com"},
		bson.M{"_id": "Charlie", "email": "charlie@example.com"},
	})

	// $lookup joins posts with authors
	pipeline = mongo.Pipeline{
		{{Key: "$lookup", Value: bson.M{
			"from":         "authors",
			"localField":   "author",
			"foreignField": "_id",
			"as":           "authorInfo",
		}}},
		{{Key: "$unwind", Value: "$authorInfo"}},
		{{Key: "$project", Value: bson.M{
			"title":  1,
			"author": 1,
			"email":  "$authorInfo.email",
			"_id":    0,
		}}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var joined []bson.M
	_ = cursor.All(ctx, &joined)

	fmt.Println("Posts with author email (lookup):")
	for _, j := range joined {
		fmt.Printf("  %v by %v (%v)\n", j["title"], j["author"], j["email"])
	}

	fmt.Println("\n=== Full pipeline: analytics query ===")

	// Complete pipeline: group posts by author with stats, sort by total views
	pipeline = mongo.Pipeline{
		{{Key: "$group", Value: bson.M{
			"_id":        "$author",
			"totalPosts": bson.M{"$sum": 1},
			"totalViews": bson.M{"$sum": "$views"},
			"avgViews":   bson.M{"$avg": "$views"},
			"allTags":    bson.M{"$addToSet": "$tags"},
		}}},
		{{Key: "$addFields", Value: bson.M{
			"avgViewsRounded": bson.M{"$round": []interface{}{"$avgViews", 0}},
		}}},
		{{Key: "$sort", Value: bson.D{{Key: "totalViews", Value: -1}}}},
		{{Key: "$limit", Value: 5}},
	}

	cursor, _ = posts.Aggregate(ctx, pipeline)
	var analytics []bson.M
	_ = cursor.All(ctx, &analytics)

	fmt.Println("Author analytics:")
	for _, a := range analytics {
		fmt.Printf("  %v — posts: %v, total views: %v, avg: %v\n",
			a["_id"], a["totalPosts"], a["totalViews"], a["avgViewsRounded"])
	}
}
