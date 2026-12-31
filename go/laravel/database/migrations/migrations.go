package migrations

import (
	"go.laravel.com/db"
	"go.laravel.com/workflow"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000004_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "0001_01_01_000005_create_features_table", Run: createFeaturesTable},
	{Name: "2026_12_01_090000_create_teams_tables", Run: createTeamsTables},
	{Name: "2026_12_01_091000_create_customers_table", Run: createCustomersTable},
	{Name: "2026_12_01_092000_create_tickets_tables", Run: createTicketsTables},
	{Name: "2026_12_01_093000_create_articles_tables", Run: createArticlesTables},
	{Name: "2026_12_01_094000_create_tags_and_attachments_tables", Run: createTagsAndAttachmentsTables},
	{Name: "2026_12_01_095000_create_invoices_tables", Run: createInvoicesTables},
	{Name: "2026_12_01_096000_create_webhooks_table", Run: createWebhooksTable},
	{Name: "2026_12_01_100000_create_devices_tables", Run: createDevicesTables},
	{Name: "2026_12_01_101000_create_courses_tables", Run: createCoursesTables},
	{Name: "2026_12_01_102000_create_bookings_tables", Run: createBookingsTables},
	{Name: "2026_12_01_103000_create_credits_tables", Run: createCreditsTables},
	{Name: "2026_12_01_104000_create_workflow_tables", Run: workflow.CreateTables},
	{Name: "2026_12_01_105000_keep_what_was_said_on_tickets", Run: keepWhatWasSaidOnTickets},
	{Name: "2026_12_01_106000_add_is_screen_to_users_table", Run: addIsScreenToUsersTable},
}
