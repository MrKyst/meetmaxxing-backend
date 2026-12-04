package repository

import (
	"context"
	"meetplanner/internal/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)
type MeetRepository struct { db *pgxpool.Pool }
func NewMeetRepository(db *pgxpool.Pool) *MeetRepository { return &MeetRepository{db} }

func (r *MeetRepository) Create(ctx context.Context, userID string, m domain.Meeting, slots []domain.Slot) (domain.Meeting,error) {
	tx,err:=r.db.Begin(ctx); if err!=nil{return m,err}; defer tx.Rollback(ctx)
	err=tx.QueryRow(ctx,`INSERT INTO meetings(organizer_id,title,description,mode,decision_mode,deadline) VALUES($1,$2,$3,$4,$5,$6) RETURNING id,created_at,status`,userID,m.Title,m.Description,m.Mode,m.DecisionMode,m.Deadline).Scan(&m.ID,&m.CreatedAt,&m.Status)
	if err!=nil{return m,err}
	for _,s:=range slots {
		if !s.EndsAt.After(s.StartsAt){return m,domain.ErrInvalid}
		_,err=tx.Exec(ctx,`INSERT INTO meeting_slots(meeting_id,starts_at,ends_at,priority) VALUES($1,$2,$3,$4)`,m.ID,s.StartsAt,s.EndsAt,s.Priority); if err!=nil{return m,err}
	}
	_,err=tx.Exec(ctx,`INSERT INTO meeting_members(meeting_id,user_id,role) VALUES($1,$2,'organizer')`,m.ID,userID); if err!=nil{return m,err}
	err=tx.Commit(ctx); return m,err
}
func (r *MeetRepository) ListForUser(ctx context.Context,userID string)([]domain.Meeting,error){
	rows,err:=r.db.Query(ctx,`SELECT m.id,m.organizer_id,m.title,m.description,m.mode,m.decision_mode,m.status,m.deadline,m.created_at FROM meetings m JOIN meeting_members mm ON mm.meeting_id=m.id WHERE mm.user_id=$1 ORDER BY m.created_at DESC`,userID)
	if err!=nil{return nil,err}; defer rows.Close()
	out:=[]domain.Meeting{}
	for rows.Next(){var m domain.Meeting; if err=rows.Scan(&m.ID,&m.OrganizerID,&m.Title,&m.Description,&m.Mode,&m.DecisionMode,&m.Status,&m.Deadline,&m.CreatedAt);err!=nil{return nil,err};out=append(out,m)}
	return out,rows.Err()
}
func (r *MeetRepository) Get(ctx context.Context,id string)(domain.MeetingResult,error){
	var res domain.MeetingResult; var m=res.Meeting
	err:=r.db.QueryRow(ctx,`SELECT id,organizer_id,title,description,mode,decision_mode,status,deadline,created_at FROM meetings WHERE id=$1`,id).Scan(&m.ID,&m.OrganizerID,&m.Title,&m.Description,&m.Mode,&m.DecisionMode,&m.Status,&m.Deadline,&m.CreatedAt)
	if err==pgx.ErrNoRows{return res,domain.ErrNotFound}; if err!=nil{return res,err}
	rows,err:=r.db.Query(ctx,`SELECT id,meeting_id,starts_at,ends_at,priority FROM meeting_slots WHERE meeting_id=$1 ORDER BY starts_at`,id); if err!=nil{return res,err}
	for rows.Next(){var s domain.Slot;if err=rows.Scan(&s.ID,&s.MeetingID,&s.StartsAt,&s.EndsAt,&s.Priority);err!=nil{rows.Close();return res,err};m.Slots=append(m.Slots,s)};rows.Close()
	vr,err:=r.db.Query(ctx,`SELECT id,meeting_id,slot_id,user_id,availability,comment,updated_at FROM votes WHERE meeting_id=$1`,id);if err!=nil{return res,err}
	for vr.Next(){var v domain.Vote;if err=vr.Scan(&v.ID,&v.MeetingID,&v.SlotID,&v.UserID,&v.Availability,&v.Comment,&v.UpdatedAt);err!=nil{vr.Close();return res,err};res.Votes=append(res.Votes,v)};vr.Close()
	res.Meeting=m;return res,nil
}
func (r *MeetRepository) Update(ctx context.Context,id,userID,title,description string,deadline *time.Time)(domain.Meeting,error){
	var m domain.Meeting
	err:=r.db.QueryRow(ctx,`UPDATE meetings SET title=$3,description=$4,deadline=$5,updated_at=now() WHERE id=$1 AND organizer_id=$2 RETURNING id,organizer_id,title,description,mode,decision_mode,status,deadline,created_at`,id,userID,title,description,deadline).Scan(&m.ID,&m.OrganizerID,&m.Title,&m.Description,&m.Mode,&m.DecisionMode,&m.Status,&m.Deadline,&m.CreatedAt)
	if err==pgx.ErrNoRows{return m,domain.ErrForbidden};return m,err
}
func (r *MeetRepository) Delete(ctx context.Context,id,userID string)error{
	tag,err:=r.db.Exec(ctx,`DELETE FROM meetings WHERE id=$1 AND organizer_id=$2`,id,userID);if err!=nil{return err};if tag.RowsAffected()==0{return domain.ErrForbidden};return nil
}
func (r *MeetRepository) UpsertVote(ctx context.Context,id,slotID,userID,availability,comment string)error{
	tag,err:=r.db.Exec(ctx,`INSERT INTO votes(meeting_id,slot_id,user_id,availability,comment) SELECT $1,$2,$3,$4,$5 WHERE EXISTS(SELECT 1 FROM meeting_members WHERE meeting_id=$1 AND user_id=$3) AND EXISTS(SELECT 1 FROM meeting_slots WHERE id=$2 AND meeting_id=$1) ON CONFLICT(meeting_id,slot_id,user_id) DO UPDATE SET availability=EXCLUDED.availability,comment=EXCLUDED.comment,updated_at=now()`,id,slotID,userID,availability,comment)
	if err!=nil{return err};if tag.RowsAffected()==0{return domain.ErrForbidden};return nil
}
func (r *MeetRepository) Finalize(ctx context.Context,id,userID,slotID string)error{
	tag,err:=r.db.Exec(ctx,`UPDATE meetings SET status='finalized',final_slot_id=$3,updated_at=now() WHERE id=$1 AND organizer_id=$2 AND EXISTS(SELECT 1 FROM meeting_slots WHERE id=$3 AND meeting_id=$1)`,id,userID,slotID)
	if err!=nil{return err};if tag.RowsAffected()==0{return domain.ErrForbidden};return nil
}
