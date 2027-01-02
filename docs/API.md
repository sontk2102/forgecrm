# ForgeCRM API

Base: `/api/v1`. Auth: `Authorization: Bearer <jwt>`.
Success envelope: `{ "data": ... }`. List: `{ "data": [...], "meta": {"page":1,"page_size":20,"total":123} }`.
Error envelope: `{ "error": {"code":"validation_error","message":"...","request_id":"..."} }`.
Codes: validation_error(400), unauthorized(401), forbidden(403), not_found(404), conflict(409), internal(500).

## Auth
- POST /auth/login {email,password} -> {token, user:{id,tenant_id,tenant_name,email,full_name,role,territory}}
- GET /auth/me -> user object (same shape)
- POST /auth/logout -> {ok:true}
Demo accounts (password `Forge@123`): admin@forgecrm.vn, manager@forgecrm.vn, sales1@forgecrm.vn, sales2@forgecrm.vn, support@forgecrm.vn (tenant ForgeTech); admin@lotus.vn (tenant Lotus Retail, isolation demo).

## Dashboard
- GET /dashboard -> {kpis:{contacts,leads,open_deals,pipeline_value,won_value,open_tickets,overdue_tickets,tasks_due_today}, funnel:[{stage,count,value}], due_tasks:[activity], sla_tickets:[ticket], recent_activities:[activity]}

## Contacts
Contact: {id,tenant_id,company_id,company_name,owner_id,owner_name,first_name,last_name,email,phone,title,source,tags:[],custom_fields:{},created_at,updated_at}
- GET /contacts?q=&company_id=&owner_id=&tag=&page=&page_size=
- POST /contacts (body as above minus ids) -> 201 contact; duplicate email/phone in tenant -> 409
- GET /contacts/{id}; PUT /contacts/{id}; DELETE /contacts/{id}

## Companies
Company: {id,name,industry,website,phone,email,address,city,owner_id,owner_name,contact_count,deal_count,created_at}
- GET /companies?q=&page= ; POST /companies; GET/PUT/DELETE /companies/{id}
- GET /companies/{id} includes contacts:[contact], deals:[deal]

## Leads
Lead: {id,first_name,last_name,email,phone,company_name,source,status(new|working|qualified|unqualified|converted),score,territory,assigned_to,assigned_name,converted_contact_id,converted_deal_id,created_at}
- GET /leads?q=&status=&source=&assigned_to=&page=
- POST /leads {.., assignment_strategy?: round_robin|least_loaded|territory} (default tenant setting)
- GET/PUT /leads/{id}; POST /leads/{id}/status {status}
- POST /leads/{id}/convert {deal_title,deal_value} -> {contact_id,company_id,deal_id}; already converted -> 409

## Deals
Deal: {id,title,company_id,company_name,contact_id,contact_name,owner_id,owner_name,stage(new|qualified|proposal|negotiation|won|lost),value,probability,expected_close_date,lost_reason,created_at,updated_at}
- GET /deals?q=&stage=&owner_id=&page= (page_size up to 200 for kanban)
- POST /deals; GET/PUT /deals/{id}; POST /deals/{id}/stage {stage,lost_reason?}

## Activities / Tasks
Activity: {id,type(task|call|meeting|note|email),subject,body,related_type(contact|company|lead|deal|ticket|none),related_id,related_label,owner_id,owner_name,due_at,completed_at,status(open|done),created_at}
- GET /activities?related_type=&related_id=&type=&status=&mine=&page=
- POST /activities; POST /activities/{id}/complete; DELETE /activities/{id}

## Tickets
Ticket: {id,subject,description,contact_id,contact_name,company_id,priority(low|medium|high|urgent),status(new|open|pending|resolved|closed),assignee_id,assignee_name,sla_due_at,overdue,created_at}
- GET /tickets?q=&status=&priority=&assignee_id=&page=
- POST /tickets; GET/PUT /tickets/{id}; POST /tickets/{id}/status {status}

## Automation
Rule: {id,name,trigger(lead_created|deal_stage_changed|ticket_created|contact_created),condition_field,condition_operator(eq|contains|gte),condition_value,action_type(create_task|send_email|add_tag|assign_owner),action_config:{},enabled,created_at}
- GET /automation/rules; POST /automation/rules; PUT /automation/rules/{id}; POST /automation/rules/{id}/toggle {enabled}
- GET /automation/executions?page= -> [{id,rule_id,rule_name,event_type,status,detail,created_at}]

## Imports
- POST /imports/contacts {filename,csv_content} -> 201 job {id,status,total_rows,success_rows,duplicate_rows,error_rows,created_at}
- GET /imports; GET /imports/{id} -> job + rows:[{row_number,status(success|duplicate|error),message}]
CSV header: first_name,last_name,email,phone,company_name,title

## Search / Admin / Settings
- GET /search?q= -> {contacts:[],companies:[],leads:[],deals:[],tickets:[]} (each item {id,label,sublabel})
- GET /audit-logs?page= (admin/manager) -> [{id,actor_name,action,entity_type,entity_id,detail,created_at}]
- GET /outbox?page= (admin/manager) -> [{id,event_type,aggregate_type,aggregate_id,status,attempts,created_at,processed_at}]
- GET /team -> [{id,email,full_name,role,territory,open_leads,open_deals,open_tickets}]
- GET /settings -> {tenant_name,assignment_strategy}; PUT /settings {assignment_strategy} (admin)
- GET /healthz, GET /readyz (no auth, outside /api/v1): {status:"ok"}
