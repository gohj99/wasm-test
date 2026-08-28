//go:build js && wasm

package main

import "syscall/js"

// 导入相关js
func importJS(doc js.Value) {
	jsContent := `
		(function() {
			const DB_NAME = "GoWASMLogDB";
			const DB_VERSION = 1;
			const STORE_NAME = "logs";

			function openLogDB() {
				return new Promise((resolve, reject) => {
					const request = indexedDB.open(DB_NAME, DB_VERSION);

					request.onupgradeneeded = function(event) {
						const db = event.target.result;

						if (!db.objectStoreNames.contains(STORE_NAME)) {
							db.createObjectStore(STORE_NAME, {
								autoIncrement: true
							});
						}
					};

					request.onsuccess = function(event) {
						resolve(event.target.result);
					};

					request.onerror = function(event) {
						reject(event.target.error);
					};
				});
			}

			// 保存日志
			window.saveLog = async function(message, level) {
				const db = await openLogDB();

				return new Promise((resolve, reject) => {
					const tx = db.transaction(STORE_NAME, "readwrite");
					const store = tx.objectStore(STORE_NAME);

					const log = {
						time: Date.now(),
						level: level || "INFO",
						message: String(message)
					};

					const request = store.add(log);

					request.onsuccess = function() {
						resolve(request.result);
					};

					request.onerror = function(event) {
						reject(event.target.error);
					};
				});
			};

			// 读取所有日志
			window.getLogs = async function() {
				const db = await openLogDB();

				return new Promise((resolve, reject) => {
					const tx = db.transaction(STORE_NAME, "readonly");
					const store = tx.objectStore(STORE_NAME);

					const request = store.getAll();

					request.onsuccess = function() {
						resolve(request.result);
					};

					request.onerror = function(event) {
						reject(event.target.error);
					};
				});
			};

			// 清空日志
			window.clearLogs = async function() {
				const db = await openLogDB();

				return new Promise((resolve, reject) => {
					const tx = db.transaction(STORE_NAME, "readwrite");
					const store = tx.objectStore(STORE_NAME);

					const request = store.clear();

					request.onsuccess = function() {
						resolve(true);
					};

					request.onerror = function(event) {
						reject(event.target.error);
					};
				});
			};
		})();
	`

	jsContext := doc.Call("createElement", "script")
	jsContext.Set("type", "text/javascript")
	jsContext.Set("text", jsContent)
	doc.Get("head").Call("appendChild", jsContext)
}
