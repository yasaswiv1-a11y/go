# Redis practice command sheet

Run these one at a time in Redis Insight Workbench. These are Redis commands entered in the GUI.

## Store and read a JSON string

    SET product:102 "{"productId":102,"name":"Pen","category":"Stationery","price":2,"stock":50}"
    GET product:102

The Browser Add Key form can also create the string. Its value is JSON text.

## Set and check expiry

    EXPIRE product:102 300
    TTL product:102

EXPIRE sets a 300-second lifetime. TTL reports the remaining seconds.

## Store and read hash fields

Use a separate key for the hash because product:102 stores a string.

    HSET product:102:details productId 102 name Pen category Stationery price 2 stock 50
    HGETALL product:102:details

## Delete keys

    DEL product:102:details
    DEL product:102

A result of (integer) 1 means Redis deleted the key.

## Key naming

Colons separate readable parts of a key, such as product:102 and product:102:details.
