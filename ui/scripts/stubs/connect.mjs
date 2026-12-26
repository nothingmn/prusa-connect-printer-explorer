// The SDK's one class this bundle branches on: a refused request.
export class ApiError extends Error {
	constructor(status, body, message) {
		super(message ?? 'refused');
		this.status = status ?? 0;
		this.code = undefined;
		this.body = body;
	}
}

export class NetworkError extends Error {}
