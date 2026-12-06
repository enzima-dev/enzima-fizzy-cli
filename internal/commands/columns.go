package commands

import "github.com/basecamp/fizzy-cli/internal/render"

// Column definitions for styled/markdown table rendering of each entity type.
var (
	boardColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Name", Field: "name"},
	}

	cardColumns = render.Columns{
		{Header: "#", Field: "number"},
		{Header: "Title", Field: "title"},
	}

	batchColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "OK", Field: "ok"},
		{Header: "Error", Field: "error"},
	}

	columnColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Name", Field: "name"},
	}

	epicColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Name", Field: "name"},
		{Header: "Status", Field: "effective_status"},
		{Header: "Schedule", Field: "schedule_status"},
		{Header: "Progress", Field: "progress.percent"},
		{Header: "Target", Field: "target_date"},
		{Header: "Wave", Field: "wave_id"},
	}

	waveColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Name", Field: "name"},
		{Header: "Phase", Field: "phase"},
		{Header: "Status", Field: "effective_status"},
		{Header: "Schedule", Field: "schedule_status"},
		{Header: "Start", Field: "start_date"},
		{Header: "Target", Field: "target_date"},
	}

	stepColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Content", Field: "content"},
		{Header: "Done", Field: "completed"},
	}

	commentColumns = render.Columns{
		{Header: "ID", Field: "id"},
	}

	tagColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Title", Field: "title"},
	}

	userColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Name", Field: "name"},
	}

	authProfileColumns = render.Columns{
		{Header: "Profile", Field: "profile"},
		{Header: "Account", Field: "account"},
		{Header: "Active", Field: "active"},
		{Header: "Board", Field: "board"},
		{Header: "Base URL", Field: "base_url"},
	}

	notificationColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Message", Field: "message"},
		{Header: "Read", Field: "read"},
	}

	pinColumns = render.Columns{
		{Header: "#", Field: "number"},
		{Header: "Title", Field: "title"},
	}

	reactionColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Content", Field: "content"},
	}

	searchColumns = cardColumns

	activityColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Action", Field: "action"},
		{Header: "Description", Field: "description"},
		{Header: "Created", Field: "created_at"},
	}

	attachmentColumns = render.Columns{
		{Header: "#", Field: "index"},
		{Header: "Filename", Field: "filename"},
		{Header: "Type", Field: "content_type"},
		{Header: "Size", Field: "filesize"},
	}

	webhookColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Name", Field: "name"},
		{Header: "URL", Field: "payload_url"},
		{Header: "Active", Field: "active"},
	}

	accountWebhookColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Board", Field: "board.name"},
		{Header: "Name", Field: "name"},
		{Header: "URL", Field: "payload_url"},
		{Header: "Headers", Field: "header_list"},
		{Header: "Active", Field: "active"},
	}

	webhookBatchColumns = render.Columns{
		{Header: "Board", Field: "board"},
		{Header: "Status", Field: "status"},
		{Header: "Webhook", Field: "webhook_id"},
		{Header: "Secret", Field: "signing_secret"},
		{Header: "Headers", Field: "headers"},
		{Header: "Reason", Field: "reason"},
	}

	webhookDeliveryColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "State", Field: "state"},
		{Header: "Created", Field: "created_at"},
		{Header: "Updated", Field: "updated_at"},
	}

	tokenColumns = render.Columns{
		{Header: "ID", Field: "id"},
		{Header: "Description", Field: "description"},
		{Header: "Permission", Field: "permission"},
		{Header: "Created", Field: "created_at"},
	}
)
