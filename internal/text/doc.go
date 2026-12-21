// Package text owns font bytes, the faces opened from them and text measurement. A face belongs to the OS thread
// that opened it, so every face lives on a worker thread of the System; callers hold font references and styles.
package text
