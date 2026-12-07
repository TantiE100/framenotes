package seed

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"framenotes/api/internal/app"
	"framenotes/api/internal/application/presentation"
	"framenotes/api/internal/domain"
)

const (
	DemoEmail = "demo@framenotes.local"
	demoName  = "Cuenta demo"
)

type runner struct {
	ctx    context.Context
	app    *app.App
	script *Script
	owner  int64
}

func (r *runner) upload(name string, data []byte) (domain.Upload, error) {
	created, err := r.app.Uploads.Create(r.ctx, r.owner, name, bytes.NewReader(data))
	if err != nil {
		return domain.Upload{}, fmt.Errorf("upload %s: %w", name, err)
	}
	return created, nil
}

func (r *runner) generate(prompt string, templateID int64, refs []presentation.UploadRef, play Play, prepare func(view presentation.View) error) (presentation.View, error) {
	view, err := r.app.Presentations.Create(r.ctx, r.owner, prompt, templateID, refs)
	if err != nil {
		return presentation.View{}, err
	}
	id := view.Presentation.ID
	datasets, err := r.app.Repositories.Datasets.List(r.ctx, id)
	if err != nil {
		return presentation.View{}, err
	}
	for _, dataset := range datasets {
		if err := r.app.Datasets.Findings(r.ctx, dataset.ID); err != nil {
			return presentation.View{}, fmt.Errorf("findings of %s: %w", dataset.Name, err)
		}
	}
	sources, err := r.app.Repositories.Sources.List(r.ctx, id)
	if err != nil {
		return presentation.View{}, err
	}
	for _, source := range sources {
		if err := r.app.Sources.Summarize(r.ctx, source.ID); err != nil {
			return presentation.View{}, fmt.Errorf("summary of %s: %w", source.Name, err)
		}
	}
	if prepare != nil {
		if err := prepare(view); err != nil {
			return presentation.View{}, err
		}
	}
	run, err := r.app.Repositories.Agent.LastRun(r.ctx, id)
	if err != nil || run == nil {
		return presentation.View{}, fmt.Errorf("the run of %d was not created: %v", id, err)
	}
	r.script.play, r.script.presentationID = play, id
	if err := r.app.Agent.Execute(r.ctx, run.ID); err != nil {
		return presentation.View{}, err
	}
	finished, err := r.app.Agent.Get(r.ctx, id, run.ID)
	if err != nil {
		return presentation.View{}, err
	}
	if finished.Status != domain.RunCompleted {
		message := "no message"
		if finished.Failure != nil {
			message = finished.Failure.Message
		}
		return presentation.View{}, fmt.Errorf("the run of %d ended %s: %s", id, finished.Status, message)
	}
	return r.app.Presentations.Get(r.ctx, r.owner, id)
}

func (r *runner) datasetID(presentationID int64, name string) (int64, error) {
	datasets, err := r.app.Repositories.Datasets.List(r.ctx, presentationID)
	if err != nil {
		return 0, err
	}
	for _, dataset := range datasets {
		if dataset.Name == name {
			return dataset.ID, nil
		}
	}
	return 0, fmt.Errorf("the presentation %d has no table %s", presentationID, name)
}

func (r *runner) sourceID(presentationID int64, name string) (int64, error) {
	sources, err := r.app.Repositories.Sources.List(r.ctx, presentationID)
	if err != nil {
		return 0, err
	}
	for _, source := range sources {
		if source.Name == name {
			return source.ID, nil
		}
	}
	return 0, fmt.Errorf("the presentation %d has no source %s", presentationID, name)
}

func Run(ctx context.Context, application *app.App, script *Script, password string) error {
	paths, err := application.Repositories.Accounts.DeleteByEmail(ctx, DemoEmail)
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	owner, err := application.Accounts.Signup(ctx, domain.Signup{Name: demoName, Email: DemoEmail, Password: password})
	if err != nil {
		return err
	}
	r := &runner{ctx: ctx, app: application, script: script, owner: owner.ID}
	templates, err := application.Templates.List(ctx, owner.ID)
	if err != nil {
		return err
	}
	builtin := map[domain.Family]int64{}
	for _, template := range templates {
		if template.BuiltinKey != nil {
			builtin[*template.BuiltinKey] = template.ID
		}
	}
	institute, err := r.upload("instituto.pptx", asset("instituto.pptx"))
	if err != nil {
		return fmt.Errorf("institute upload: %w", err)
	}
	imported, err := application.Templates.Import(ctx, owner.ID, institute, "Instituto Ejemplo", domain.FamilyAcademic)
	if err != nil {
		return fmt.Errorf("template import: %w", err)
	}
	if err := application.Uploads.Consume(ctx, institute); err != nil {
		return err
	}
	if _, err := application.Preferences.Create(ctx, owner.ID, domain.PreferenceLanguageTone, "Escribe en tono formal y en tercera persona"); err != nil {
		return err
	}
	if err := r.sales(builtin[domain.FamilyExecutive]); err != nil {
		return err
	}
	if err := r.defense(imported.ID); err != nil {
		return err
	}
	if err := r.proposal(builtin[domain.FamilyProposal]); err != nil {
		return err
	}
	if err := r.class(builtin[domain.FamilyClass]); err != nil {
		return err
	}
	slog.Info("seed ready", "email", DemoEmail)
	return nil
}

func (r *runner) sales(template int64) error {
	plan, err := r.upload("plan-comercial.pdf", asset("plan-comercial.pdf"))
	if err != nil {
		return err
	}
	sales, err := r.upload("ventas.xlsx", asset("ventas.xlsx"))
	if err != nil {
		return err
	}
	goalsFile, err := r.upload("ventas.xlsx", asset("ventas.xlsx"))
	if err != nil {
		return err
	}
	ventas, metas := "Ventas", "Metas"
	r.script.findings["ventas.xlsx · Ventas"] = salesFindings()
	r.script.findings["ventas.xlsx · Metas"] = goalsFindings()
	var salesID, goalsID, planID int64
	prepare := func(view presentation.View) error {
		var err error
		id := view.Presentation.ID
		if salesID, err = r.datasetID(id, "ventas.xlsx · Ventas"); err != nil {
			return err
		}
		if goalsID, err = r.datasetID(id, "ventas.xlsx · Metas"); err != nil {
			return err
		}
		planID, err = r.sourceID(id, "plan-comercial.pdf")
		return err
	}
	var play Play = func(env *Env) (string, error) {
		return salesDeck(salesID, goalsID, planID)(env)
	}
	if _, err := r.generate("Arma la presentación de resultados comerciales 2026 para el directorio con las ventas del año, por región, mes y categoría, las metas y lo que decía el plan comercial.", template,
		[]presentation.UploadRef{{UploadID: plan.ID}, {UploadID: sales.ID, Sheet: &ventas}, {UploadID: goalsFile.ID, Sheet: &metas}}, play, prepare); err != nil {
		return err
	}
	return nil
}

func (r *runner) defense(template int64) error {
	profile, err := r.upload("perfil-proyecto.docx", profileDocument())
	if err != nil {
		return err
	}
	answers, err := r.upload("encuesta.csv", survey())
	if err != nil {
		return err
	}
	r.script.findings["encuesta.csv"] = surveyFindings()
	var surveyID, profileID int64
	prepare := func(view presentation.View) error {
		var err error
		id := view.Presentation.ID
		if surveyID, err = r.datasetID(id, "encuesta.csv"); err != nil {
			return err
		}
		profileID, err = r.sourceID(id, "perfil-proyecto.docx")
		return err
	}
	play := func(env *Env) (string, error) { return defenseDeck(surveyID, profileID)(env) }
	_, err = r.generate("Prepara la defensa de mi proyecto de separación de residuos en el campus con el perfil del proyecto y la encuesta a estudiantes.", template,
		[]presentation.UploadRef{{UploadID: profile.ID}, {UploadID: answers.ID}}, play, prepare)
	return err
}

func (r *runner) proposal(template int64) error {
	_, err := r.generate("Prepara una propuesta de soporte técnico para Cliente Ejemplo S.A. con tres planes: Básico para 10 equipos y 1 200 Bs al mes, Estándar para 30 equipos y 2 900 Bs al mes, y Completo para 60 equipos y 5 400 Bs al mes, con respuesta en 24, 8 y 4 horas.", template, nil, proposalDeck(), nil)
	return err
}

func (r *runner) class(template int64) error {
	_, err := r.generate("Arma una clase introductoria de bases de datos relacionales para estudiantes de tercer semestre.", template, nil, classDeck(), nil)
	return err
}
