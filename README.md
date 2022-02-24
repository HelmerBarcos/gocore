# Go Core - OAuth2 Core Server
OAuth2 pkg written in Golang
4.3 Resource Owner Password Credentials Grant
https://datatracker.ietf.org/doc/html/rfc6749#section-4.3
## Example - How to implement the core pkg ?
https://gitlab.com/barcos.co/gocore-example

## Installation
`go get gitlab.com/barcos.co/gocore`

# Tagging a Version
1. list all tags -> `git tag -n`
2. delete tag `git tag -d tag_name`
3. `git tag vx.x.x` example `export V=v0.0.32 && git tag $V && git push origin $V`
- https://blog.golang.org/publishing-go-modules^
- https://blog.golang.org/v2-go-modules

## Usage
Use examples liberally, and show the expected output if you can. It's helpful to have inline the smallest example of usage that you can demonstrate, while providing links to more sophisticated examples if they are too long to reasonably include in the README.

## Support
Tell people where they can go to for help. It can be any combination of an issue tracker, a chat room, an email address, etc.

## Roadmap
If you have ideas for releases in the future, it is a good idea to list them in the README.

## Contributing
State if you are open to contributions and what your requirements are for accepting them.

For people who want to make changes to your project, it's helpful to have some documentation on how to get started. Perhaps there is a script that they should run or some environment variables that they need to set. Make these steps explicit. These instructions could also be useful to your future self.

You can also document commands to lint the code or run tests. These steps help to ensure high code quality and reduce the likelihood that the changes inadvertently break something. Having instructions for running tests is especially helpful if it requires external setup, such as starting a Selenium server for testing in a browser.

## Authors and acknowledgment
Just me Helmer Barcos
https://barcos.co
## License
MIT
## Project status
If you have run out of energy or time for your project, put a note at the top of the README saying that development has slowed down or stopped completely. Someone may choose to fork your project or volunteer to step in as a maintainer or owner, allowing your project to keep going. You can also make an explicit request for maintainers.
