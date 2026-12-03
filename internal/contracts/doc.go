// Package contracts is the single owner of every message that crosses a
// service boundary.
//
// A producer and a consumer used to declare their own copy of the same event.
// The copies drifted - the publisher sent `id` while the consumer read
// `productId` - and the shared type registry resolved the wrong struct by short
// name, so consumption silently failed. Declaring the wire contract once, in a
// module both sides depend on, makes that class of bug impossible: there is one
// struct, one set of JSON tags, and one constructor.
//
// This module depends only on internal/platform and never on a service. A service
// importing another service is the import cycle this layout exists to prevent;
// a shared contract module is the seam that keeps them decoupled.
package contracts
