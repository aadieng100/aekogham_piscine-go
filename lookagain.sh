#!/bin/bash
find . -name "*sh" | sort -nr | cut -d '/' -f2 | sed 's/\.//' | sed 's/sh//'
