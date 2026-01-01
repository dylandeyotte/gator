Requirements 
-Go
-PostgreSQL
-Goose (only for running migrations)

Insallation
From the repo root: go install

Setup
Create PostgreSQL database: createdb gator
Create gatorconfig.json in home directory to be read from

Commands
Commands are self explanatory
"login" and "register" take names as arguments
"agg" takes time argument (10s, 5m etc)
"addfeed" takes 2 arguments, name and url
"browse" takes a browsing limit, defualt is 2
"follow" and "unfollow" take url arguments
All other commands do not take arguments