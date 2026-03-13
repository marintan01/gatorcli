!-- about the project -->
# gatorcli


this project has the scope to manage recent feed and posts that can be retrieve from a given url. 
it is possibile to have multiple user and each user can follow feed from a given url

i want to add that this project started as learing course from [boot.dev - build a blog aggregator](https://www.boot.dev/courses/build-blog-aggregator-golang)

<!-- getting started -->
## getting started

to get started simply follow the guide below with the prerequisites

### prerequisites

this is an example of how to list things you need to use the software and how to install them.
* go
  ```sh
  brew install go
  ```

* postgres
  ```sh
  brew install postgres
  ```

### installation

1. clone the repo
   ```sh
   git clone https://github.com/marintan01/gatorcli
   ```
2. create the file `~/gatorconfig.json`
3. start the program with
   ```sh
   gator help
   ```



<!-- usage examples -->
## usage

to commands currectly present are:

| command | description |
| :--- | :--- |
| `help` | shows the list of commands |
| `login <usernname>` | to log on with the given user name | 
| `register <usernname>` | creates the given user and it will login |
| `reset` | delets all the users from the database be carefull |
| `agg <timestamp>` | updates the oldest to update feed |
| `addfeed <url>` | add the given feed to the databse |
| `feeds` | gets a list of all the feed for the current user |
| `follow <url>` | follows the feeds of the given feed url | 
| `following` | a list of all the feed followed | 
| `unfollow <url>` | unfollow the given feed url |
| `browse <limit>` | shows a list of the most recent posts |

each command has to start with **gator** the name of the programm


<!-- roadmap -->
## roadmap

- [ ] add sorting and filtering options to the browse command
- [ ] add pagination to the browse command
- [ ] add concurrency to the agg command so that it can fetch more frequently
- [ ] add a search command that allows for fuzzy searching of posts
- [ ] add bookmarking or liking posts
- [ ] add a tui that allows you to select a post in the terminal and view it in a more readable format (either in the terminal or open in a browser)
- [ ] add an http api (and authentication/authorization) that allows other users to interact with the service remotely
- [ ] write a service manager that keeps the agg command running in the background and restarts it if it crashes

