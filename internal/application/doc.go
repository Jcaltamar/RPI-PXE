// Package application composes read-only Slice 0 safety workflows.
//
// Slice 0 has no operational adapters: deployment, storage publication, network,
// service, process, SSH, image, backup, and restore capabilities are unavailable.
// Its rollback boundary is limited to removing Slice 0 application and fixture files;
// no host or legacy state is changed.
package application
