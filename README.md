# Gator - RSS feed downloader from boot.dev course
This is incomplete tools which uses database to store:
* users
* feeds
* subscribes to feeds
* posts (title, url and body HTML)

The program runs on golang with postgresql db.

You can install gator using go install command:
```
go install github.com/Wezax/gator
```

Gator uses config file at `~\.gatorconfig`. It's a json:
```json
{
  "db_url": "postgres_db_url"
}
```