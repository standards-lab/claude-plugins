// Command archive-clone checks a local clone before it is archived:
// archive-clone [--apply] <repo> <category> [<archive>]. It prints every
// refusal and the clone's ignored files, and exits 1 if the clone is refused
// and 2 on a usage error. The archive package holds the logic.
package main
