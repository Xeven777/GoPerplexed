# 🔍 GoPerplexed

A powerful, concurrent web search and scraping tool built in Go that leverages the Brave Search API to find and extract clean text content from web pages.

## ✨ Features

- **🚀 Fast Concurrent Scraping**: Utilizes Go's goroutines for parallel processing
- **🔍 Brave Search Integration**: Uses Brave Search API for accurate results
- **📄 Clean Text Extraction**: Removes scripts, styles, and navigation elements
- **🎯 Smart Content Detection**: Prioritizes main content areas
- **📊 Progress Tracking**: Real-time progress bars and statistics
- **🛡️ Robust Error Handling**: Gracefully handles network issues and invalid content
- **📁 Organized Output**: Saves results in structured text files
- **🌐 UTF-8 Support**: Handles various character encodings properly

## 🛠️ Installation

### Prerequisites
- Go 1.24.4 or higher
- Brave Search API key (free tier available)

### Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/xeven777/goperplexed.git
   cd goperplexed
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Set up environment variables:**
   Create a `.env` file in the project root:
   ```bash
   BRAVE_API_KEY=your_brave_api_key_here
   ```

4. **Get your Brave Search API key:**
   - Visit [Brave Search API](https://search.brave.com/api)
   - Sign up for a free account
   - Generate your API key

5. **Build the application:**
   ```bash
   go build -o goperplexed
   ```

## 🚀 Usage

### Basic Usage
```bash
./goperplexed
```

The application will prompt you to enter a search query. After entering your query, it will:
1. Search using the Brave Search API
2. Display found results
3. Scrape each page concurrently
4. Save clean text content to the `results/` directory

### Example Output Structure
```
results/
├── page_1_Example_Website_Title.txt
├── page_2_Another_Great_Article.txt
├── page_3_Relevant_Blog_Post.txt
└── ...
```

## 🏗️ Architecture

### Core Components

- **`main.go`**: Entry point, user interface, and orchestration
- **`types.go`**: Data structures and type definitions
- **`utils.go`**: Utility functions for scraping and text processing

### Key Functions

- **`BraveSearch()`**: Interfaces with Brave Search API
- **`ScrapeCleanText()`**: Extracts clean text from web pages
- **`SaveTextToFile()`**: Saves processed content to files
- **`CleanUTF8()`**: Ensures proper UTF-8 encoding

### Concurrency Model

The application uses a worker pool pattern:
- Number of workers = CPU cores
- Each worker processes URLs independently
- Progress is tracked across all workers
- Results are saved immediately upon completion

## 📊 Dependencies

- **[goquery](https://github.com/PuerkitoBio/goquery)**: HTML parsing and manipulation
- **[godotenv](https://github.com/joho/godotenv)**: Environment variable management
- **[promptui](https://github.com/manifoldco/promptui)**: Interactive command-line prompts
- **[spinner](https://github.com/briandowns/spinner)**: Loading animations
- **[progressbar](https://github.com/schollz/progressbar)**: Progress visualization
- **[color](https://github.com/fatih/color)**: Colored terminal output

## 🔧 Configuration

### Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `BRAVE_API_KEY` | Your Brave Search API key | Yes |

### Search Parameters

The application uses the following search parameters:
- **Count**: 15 results per search
- **Format**: JSON response
- **Encoding**: Gzip compression supported

## 🎯 Text Processing

### Content Extraction Strategy

1. **HTML Parsing**: Uses goquery for robust DOM manipulation
2. **Element Removal**: Strips scripts, styles, navigation, and forms
3. **Content Prioritization**: Focuses on main content areas (`main`, `article`, `section`)
4. **Text Cleaning**: Normalizes whitespace and removes invalid characters
5. **UTF-8 Validation**: Ensures proper character encoding

### File Naming Convention

Files are saved with the pattern:
```
page_{rank}_{sanitized_title}.txt
```

Where:
- `rank`: Search result position (1-based)
- `sanitized_title`: Cleaned version of the page title

## 🚨 Error Handling

The application handles various error scenarios:
- Invalid API keys
- Network timeouts
- Invalid URLs
- Charset encoding issues
- File system errors
- HTML parsing failures

## 📈 Performance

- **Concurrent Processing**: Utilizes all CPU cores
- **Memory Efficient**: Streams content processing
- **Progress Tracking**: Real-time status updates
- **Graceful Degradation**: Continues processing despite individual failures

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature-name`
3. Commit your changes: `git commit -am 'Add feature'`
4. Push to the branch: `git push origin feature-name`
5. Submit a pull request

## 🌟 Author

**Anish** - [anish7.me](https://www.anish7.me)

---

*Made with ❤️ and Go*
