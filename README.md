Installation: 
-
1. Install go version 1.27 or later: ``https://go.dev/dl/``
2. Install Postgres version 18.6 or later: `` https://www.postgresql.org/download/``
3. Install goose with: ``go install github.com/pressly/goose/v3/cmd/goose@latest``
4. Install the gator CLI with: ``go install github.com/vitasukka/gator``
***
Setup:
-
1. Postgres setup
    - connect to Postgres via psql: ``psql 'postgres://username:passwd@localhost:5432'``
    - create the gator database: ``CREATE DATABASE gator;``
2. Run the database migrations using goose:
    - download the .sql files from the ./sql/schema/ directory
    - open the terminal in the directory you downloaded the .sql files to and run: ``goose postgres 'postgres://username:passwd@localhost:5432/gator' up``
3. In your users home directory create the file .gatorconfig.json and set db_url to your Postgres connection string:
    - don't forget to put  ``?sslmode=disable`` at the end of your db url 
  ```
  {
   "db_url": "postgres://username:passwd@localhost:5432/gator?sslmode=disable"
  }
  ```
***

Usage:
-

Gator provides the following commands:



Example usage:
````
1. register
Args: username
Desc: Registers a new user.
Example usage: gator register lukas

2. login 
Args: username
Desc: Changes the current user.
Example usage: gator login lukas

3. reset
Args:
Desc: Resets the entire Database. Only use if you are sure of what you are doing
Example usage: gator reset

4. users
Args:
Desc: Lists all the users in the database.
Example usage: gator users

5. agg
Args: duration in the form of "2m0s" for 2 minutes 0 seconds etc.
Desc: Continously fetches the feed that hasnt been fetched the longest after the given interval. Stores new posts from the fetched feed in the database.
Example usage: gator agg 2m

6. addfeed
Args: name of the feed, url to the rss feed
Desc: Adds a new rss feed to the database. The current user will automatically follow this feed.
Example usage: gator addfeed "Tech Crunch" https://techcrunch.com/feed/

7. feeds
Args:
Desc: Lists all the feeds in the database.
Example usage: gator feeds

8. follow
Args: url
Desc: The current user will follow the feed if the provided url belongs to a feed in the database.
Example usage: gator follow https://techcrunch.com/feed/

9. following
Args:
Desc: Lists all the feeds the current user is following
Example usage: gator following

10. unfollow
Args: url 
Desc: The current user will unfollow the feed if the provided url belongs to a feed in the database that he is following.
Example usage: gator unfollow https://techcrunch.com/feed/

11. browse
Args: limit (default = 2)
Desc: Lists all the posts from the feeds the current user is following up to the given limit. Starts with the newest post.
Example usage: gator browse 5

````