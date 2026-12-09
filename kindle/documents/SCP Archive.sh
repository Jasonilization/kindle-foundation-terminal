#!/bin/sh
# Name: SCP Archive
# Author: Local archival terminal
# UseHooks
#
# Winterbreak scriptlet. Lives in /mnt/us/documents and is opened from the library.
# It does not replace the system reader.

on_run() {
    sh /mnt/us/extensions/scp_archive/bin/launch.sh
}
