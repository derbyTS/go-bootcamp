## Installation

```bash
brew tap mongodb/brew
brew trust mongodb/brew
brew install mongodb-community
# install mongo compass via web installer
```

```bash
brew services start mongodb-community
mongosh
brew services stop mongodb-community

mongod --version
mongosh --version
```

```sql
use myDatabase;
db.myCollection.insertOne({name: "John", age: 30, city: "New York"});
db.myCollection.insertMany([{name: "Alice", age: 25, city: "Los Angeles"}, {name: "Bob", age: 28, city: "Chicago"}]);
db.myCollection.find();
db.myCollection.find({age:{$gt:25}});
db.myCollection.updateOne({name:"John"}, {$set: {age:31}});
db.myCollection.updateMany({age: {$gt: 25}}, {$set: {city: "San Francisco"}});
db.myCollection.deleteOne({name: "Alice"});
db.myCollection.deleteMany({age: {$gt: 25}});
db.myCollection.drop();
db.myCollection.renameCollection("newCollectionName");
db.newCollectionName.find();
```
