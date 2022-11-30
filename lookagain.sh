#!/bin/bash
find . -name "*.sh" | sort -nr | cut -d '.' -f2
