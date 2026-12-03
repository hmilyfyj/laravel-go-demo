package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(RecordActivity),
	laravel.Listen(RecordWorkflowCompleted),
	laravel.Listen(RecordWorkflowFailed),
	laravel.Listen(RecordWorkflowCancelled),
}
