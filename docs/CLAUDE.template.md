# <PROJECT_NAME>

<PROJECT_NAME> goal is to ... 

<PROJECT_NAME> technologies are mostly 

## Structure

We follow the Vanadium structure: Project/Modules/packages/files->(interface, classes, functions)

We use the DDD methodology, with boundaries, aggregates, satellites. The Ubiquitous Language is written in one `./vanadium/ubiquitous-language/<domain>.ul.md` file per domain, the domains listed in `./vanadium/ddd/domains.md`.

Code, UL and `documentation/` folder are written in english. Vanadium features files are written in <YOUR_LANGUAGE | ENGLISH>.


## Mandatory Documentation

These files must be read at the start of each context

./README.md
./documentation/description.md
./vanadium/ddd/domains.md
./vanadium/ubiquitous-language/*.ul.md

## Features

Features are in the `./vanadium/features` folder

## Handoff

Handoffs are files sent by Claude Design, Claude Code, Skyscraper, or other sources. The goal is to implement what has been thought or tried elsewhere on the project. In some occasion, this project can deposit there a handoff that another project will implement.

Handoffs files are in `./handoffs` folder