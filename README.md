# Groupie Tracker

A simple Go web application that displays band information and their tour dates/locations by consuming the [Groupie Trackers API](https://groupietrackers.herokuapp.com/api).

## Features

- **Artists List**: Browse a gallery of all artists with thumbnails.  
- **Artist Details**: View each artist’s first album, members, creation date, and tour schedule.  
- **Tour Dates & Locations**: See a nested list of every city and the dates the artist played there.

## Prerequisites

- Go 1.18 or higher  
- Internet access (to fetch data from the API)

## Installation

```bash
# Clone the repo
git clone <your-repo-url> groupie-tracker
cd groupie-tracker

# Download dependencies
go mod download
```

## Usage

```bash
# Run the server
go run .

# Or build a standalone binary:
go build -o groupie-tracker .
./groupie-tracker
```

Then open your browser at:  
```
http://localhost:8080
```

- **Home**: `GET /` or `/home` — lists all artists  
- **Artist Detail**: `GET /submit?value={id}` — shows details & tour dates for artist with numeric ID  
- **About Us**: `GET /aboutus` — static info page  

## Project Structure

```
.
├── main.go               # application entrypoint & router setup
├── go.mod                # module definition
├── global.go             # embedded templates & static assets
├── frontend
│   ├── static
│   │   └── style.css     # global styles
│   └── template
│       ├── home.html
│       ├── artist.html
│       ├── aboutus.html
│       ├── 404.html
│       ├── 405.html
│       └── 500.html
└── backend
    ├── handler.go        # main HTTP handler logic
    └── helpers
        ├── buildLocationDateList.go  # map→slice conversion & sorting logic
        ├── fetchData.go              # low‑level API fetch functions
        ├── loadDataSet.go            # artist/locations/dates JSON loader
        ├── renderTemplate.go         # template parsing & execution
        ├── serveEmbeddedFile.go      # static file handler
        └── serveError.go             # custom error pages
```


