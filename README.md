# Description

QR sharing tool is a simple tool that can serve files on your machine for local network.

## Build

Use [build.bat](build.bat) to build the app or any other way of building Go apps such as `go build main.go`.

## Usage

First of all, I recommend you to add the executable to your PATH variable to make usage easier.

There are two options of how to use this program:
1. CLI tool
2. Windows context menu

If you prefer CLI, then you can use this tool like that: `share-file path/to/file`. Where "share-file" is name of binary you built on Build stage, and "path/to/file" is absolute path to the file you want to share.

If you like GUI more, then Windows context menu is your choice. You can add the program to the context menu by running [add_to_context_menu.bat](add_to_context_menu.bat) script. "Поделиться через QR код" option will appear in your menu.

This tool requires 18008 port (probably it will be configurable in future). And also don't forget to make your device visible in networks.

When you lauch this program, it starts http server on 18008 port and local IP address. The program will give you QR code to download a file and a short link which is encoded in QR. You can use both of them. Program will run for 5 minutes or unless you stop it.

**Important** thing: this tool can't run in multiple instances, so you will have to stop the program and run with new arguments if you want to share multiple files.
