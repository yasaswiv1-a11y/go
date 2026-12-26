use store_db

// Add or refresh sample products without duplicate productId values.
db.products.updateOne({ productId: 102 }, { $set: { productId: 102, name: "Pen", category: "Stationery", price: 2, stock: 50 } }, { upsert: true })
db.products.updateOne({ productId: 103 }, { $set: { productId: 103, name: "Mug", category: "Kitchen", price: 8, stock: 15 } }, { upsert: true })
db.products.updateOne({ productId: 104 }, { $set: { productId: 104, name: "Pencil", category: "Stationery", price: 1, stock: 120 } }, { upsert: true })

// READ
db.products.find({})
db.products.find({ category: "Stationery" })

// UPDATE
db.products.updateOne({ productId: 102 }, { $set: { stock: 50 } })

// DELETE a temporary document
db.products.insertOne({ productId: 999, name: "Temporary practice item", category: "Practice", price: 0, stock: 0 })
db.products.deleteOne({ productId: 999 })

// Single-field and compound indexes
db.products.createIndex({ category: 1 })
db.products.createIndex({ category: 1, price: 1 })

// Explain query plans and execution statistics
db.products.find({ category: "Stationery" }).explain("executionStats")
db.products.find({ category: "Stationery", price: { $gte: 2 } }).sort({ price: 1 }).explain("executionStats")

// Aggregation: match, group, then sort
db.products.aggregate([
  { $match: { price: { $gte: 0 } } },
  { $group: { _id: "$category", productCount: { $sum: 1 }, totalStock: { $sum: "$stock" } } },
  { $sort: { totalStock: -1 } }
])
