package controllers

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"github.com/golangcollege/sessions"
	"github.com/makeict/MESSforMakers/models"
	"github.com/makeict/MESSforMakers/util"
	"github.com/makeict/MESSforMakers/views"
)

// Template and message names shared by the user handlers.
const (
	signupPage     = "signup.gohtml"
	errDefaultData = "could not generate default data"
)

// UserController implements the handlers required for user management
type UserController struct {
	Controller
	UserView views.View
}

// Initialize performs the required setup for a user controller
func (uc *UserController) Initialize(cfg *util.Config, um Users, l *util.Logger, s *sessions.Session) error {
	uc.setup(cfg, um, l, s)

	uc.UserView = views.View{}

	if err := uc.UserView.LoadTemplates("user"); err != nil {
		return fmt.Errorf("Error loading user templates: %v", err)
	}

	return nil
}

// SignupForm displays the signup form
func (uc *UserController) SignupForm() func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		td, err := uc.DefaultData(r)
		if err != nil {
			http.Error(w, errDefaultData, http.StatusInternalServerError)
			return
		}
		td.Add("Form", util.NewForm(nil))

		if err := uc.UserView.Render(w, r, signupPage, td); err != nil {
			uc.serverError(w, err)
			return
		}
	})
}

// List generates alist of all users to display. For admin purposes.
func (uc *UserController) List() func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		page, sort := ParseListQuery(r.URL.Query())

		users, err := uc.Users.GetAll(ListPageSize, page, sort, "asc")
		if err != nil {
			uc.serverError(w, err)
			return
		}

		td, err := uc.DefaultData(r)
		if err != nil {
			http.Error(w, errDefaultData, http.StatusInternalServerError)
			return
		}
		td.Add("Users", users)
		if err := uc.UserView.Render(w, r, "users.gohtml", td); err != nil {
			uc.serverError(w, err)
			return
		}
	})
}

// Show gets the parameter from the url and gets the details for that user from the database
func (uc *UserController) Show() func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, ok := util.IntOK(vars["id"], 1, math.MaxInt32)
		if !ok {
			uc.clientError(w, http.StatusBadRequest)
			return
		}
		user, err := uc.Users.Get(id)
		if err != nil {
			uc.serverError(w, err)
			return
		}

		td, err := uc.DefaultData(r)
		if err != nil {
			uc.serverError(w, err)
			return
		}

		td.Add("User", user)
		uc.Logger.Printf("user: %+v", user)

		if err := uc.UserView.Render(w, r, "show.gohtml", td); err != nil {
			uc.serverError(w, err)
			return
		}
	})
}

// New saves a new user to the database
func (uc *UserController) New() func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if err := r.ParseForm(); err != nil {
			uc.clientError(w, http.StatusBadRequest)
			return
		}
		form := util.NewForm(r.PostForm)

		signup, ok := ValidateSignup(form, time.Now())
		if !ok {
			td, err := uc.DefaultData(r)
			if err != nil {
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}

			//TODO this erases any existing flash messages. refactor to have flash be a slice of strings
			td.Flash = "There were errors saving the form"

			//To minimize the number of times the plaintext password is passed back and forth, remove it before responding
			form.Set(FieldPassword, "")
			form.Set(FieldPasswordConfirm, "")

			td.Add("Form", form)
			if err := uc.UserView.Render(w, r, signupPage, td); err != nil {
				uc.serverError(w, err)
			}
			return
		}

		u := &models.User{
			Name:             signup.Name,
			Email:            signup.Email,
			Password:         signup.Password,
			DOB:              signup.DOB,
			Phone:            signup.Phone,
			TextOK:           signup.TextOK,
			MembershipStatus: 1,
			MembershipOption: signup.MembershipOption,
		}

		if err := uc.Users.Create(u); err != nil {

			td, err2 := uc.DefaultData(r)
			if err2 != nil {
				http.Error(w, errDefaultData, http.StatusInternalServerError)
				return
			}

			form.Set(FieldPassword, "")
			form.Set(FieldPasswordConfirm, "")

			// Database errors stay in the log; the visitor only learns the save failed.
			uc.Logger.Printf("could not save user: %v", err)
			td.Flash = "Could not save user"

			td.Add("Form", form)
			if err := uc.UserView.Render(w, r, signupPage, td); err != nil {
				uc.serverError(w, err)
			}
			return
		}

		uc.Session.Put(r, "flash", "Successfully saved user!")

		http.Redirect(w, r, UserPath(u.ID), http.StatusSeeOther)
		return
	})
}

// LoginForm displays the log in form a
func (uc *UserController) LoginForm() func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "login form not implemented yet", http.StatusInternalServerError)
		return
	})
}

// LoginUser performs a login
func (uc *UserController) LoginUser() func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "login user not implemented yet", http.StatusInternalServerError)
		return
	})
}

// Logout logs a user out
func (uc *UserController) Logout() func(http.ResponseWriter, *http.Request) {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "logout not implemented yet", http.StatusInternalServerError)
		return
	})
}
