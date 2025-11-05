# Triple-S Project - Simple Storage Service

## Overview
Triple-S is a Simple Storage Service designed to manage **buckets** and **objects** using RESTful APIs. This service mimics Amazon S3 storage with functionality to create, list, delete buckets, and upload, retrieve, or delete objects.

The server is built in **Go** and interacts with the file system for storage management. It stores bucket and object metadata in CSV files for persistence.

## Features

- **Bucket Management**:
  - Create, list, and delete buckets.
  - Bucket names must follow Amazon S3 conventions.
  - Bucket metadata is stored in `buckets.csv`.

- **Object Management**:
  - Upload, retrieve, and delete objects within buckets.
  - Object metadata (key, size, content type, and last modified time) is stored in `objects.csv` for each bucket.

- **Error Handling**:
  - Proper HTTP status codes for successful and erroneous operations.
  - Handles file access errors gracefully.

## Requirements

- **Go 1.x**
- A system with the ability to execute Go programs.

## Setup and Usage

To start the service, you need to specify two arguments:
- `--port <N>`: Port number the server should listen on.
- `--dir <S>`: Directory where files (buckets and objects) will be stored.

### Example Usage

```bash
$ ./triple-s --port 8080 --dir ./data
