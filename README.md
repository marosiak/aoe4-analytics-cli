# Age of empires 4 analytics

Let's assume you've played a lot of matches with your mate, and you want to see win/lose ratio - This tool will scrap aoe4world in order to extract such data, then you can either forget about results or feed your ego xD 

## Quickstart

1. Download bin for your OS / build it yourself
2. Put the bin to $PATH or just use explicilty
3. Login at aoe4world.com
4. Copy cookie value of `_aoe4world_session`



### This will use default profile url which is my profile :)
```aoe4-analytics --cookie your_cookie_goes_here```
### Feel free to specify your url
```aoe4-analytics --cookie your_cookie_goes_here --profile https://aoe4world.com/players/23998453-Lil_Wojltyla/games?page=1"```


## More options
```aoe4-analytics --help```

## PS. This project is made poorly, because time was priority
It works for now, but it relies in scrapping, even winning condition is based on tailwind class - so it may change any day and stop working
