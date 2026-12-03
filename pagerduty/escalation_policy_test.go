package pagerduty

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

func TestEscalationPoliciesList(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/escalation_policies", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		w.Write([]byte(`{"escalation_policies": [{"id": "1"}]}`))
	})

	resp, _, err := client.EscalationPolicies.List(&ListEscalationPoliciesOptions{})
	if err != nil {
		t.Fatal(err)
	}

	want := &ListEscalationPoliciesResponse{
		EscalationPolicies: []*EscalationPolicy{
			{
				ID: "1",
			},
		},
	}

	if !reflect.DeepEqual(resp, want) {
		t.Errorf("returned \n\n%#v want \n\n%#v", resp, want)
	}
}

func TestEscalationPoliciesCreate(t *testing.T) {
	setup()
	defer teardown()

	input := &EscalationPolicy{Name: "foo"}

	mux.HandleFunc("/escalation_policies", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "POST")
		v := new(EscalationPolicyPayload)
		json.NewDecoder(r.Body).Decode(v)
		if !reflect.DeepEqual(v.EscalationPolicy, input) {
			t.Errorf("Request body = %+v, want %+v", v, input)
		}
		w.Write([]byte(`{"escalation_policy": {"name": "foo", "id": "1"}}`))
	})

	resp, _, err := client.EscalationPolicies.Create(input)
	if err != nil {
		t.Fatal(err)
	}

	want := &EscalationPolicy{
		Name: "foo",
		ID:   "1",
	}

	if !reflect.DeepEqual(resp, want) {
		t.Errorf("returned \n\n%#v want \n\n%#v", resp, want)
	}
}

func TestEscalationPoliciesDelete(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/escalation_policies/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "DELETE")
		w.WriteHeader(http.StatusNoContent)
	})

	if _, err := client.EscalationPolicies.Delete("1"); err != nil {
		t.Fatal(err)
	}
}

func TestEscalationPoliciesGet(t *testing.T) {
	setup()
	defer teardown()

	mux.HandleFunc("/escalation_policies/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		w.Write([]byte(`{"escalation_policy": {"id": "1"}}`))
	})

	resp, _, err := client.EscalationPolicies.Get("1", &GetEscalationPolicyOptions{})
	if err != nil {
		t.Fatal(err)
	}

	want := &EscalationPolicy{
		ID: "1",
	}

	if !reflect.DeepEqual(resp, want) {
		t.Errorf("returned \n\n%#v want \n\n%#v", resp, want)
	}
}

func TestEscalationPoliciesUpdate(t *testing.T) {
	setup()
	defer teardown()

	input := &EscalationPolicy{
		Name: "foo",
	}

	mux.HandleFunc("/escalation_policies/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		w.Write([]byte(`{"escalation_policy": {"name": "foo", "id": "1"}}`))
	})

	resp, _, err := client.EscalationPolicies.Update("1", input)
	if err != nil {
		t.Fatal(err)
	}

	want := &EscalationPolicy{
		Name: "foo",
		ID:   "1",
	}

	if !reflect.DeepEqual(resp, want) {
		t.Errorf("returned \n\n%#v want \n\n%#v", resp, want)
	}
}

func TestEscalationPoliciesUpdateTeams(t *testing.T) {
	setup()
	defer teardown()

	input := &EscalationPolicy{
		Name:  "foo",
		ID:    "1",
		Teams: []*TeamReference{},
	}

	mux.HandleFunc("/escalation_policies/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		v := new(EscalationPolicyPayload)
		json.NewDecoder(r.Body).Decode(v)
		if !reflect.DeepEqual(v.EscalationPolicy, input) {
			t.Errorf("Request body = %+v, want %+v", v, input)
		}
		w.Write([]byte(`{"escalation_policy": {"name": "foo", "id": "1", "teams": []}}`))
	})

	_, _, err := client.EscalationPolicies.Update("1", input)
	if err != nil {
		t.Fatal(err)
	}
}

func TestEscalationPoliciesUpdateSendOchonsThroughLevel(t *testing.T) {
	setup()
	defer teardown()

	level := 2
	input := &EscalationPolicy{Name: "foo", SendOchonsThroughLevel: &level}

	mux.HandleFunc("/escalation_policies/1", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "PUT")
		v := new(EscalationPolicyPayload)
		json.NewDecoder(r.Body).Decode(v)
		if !reflect.DeepEqual(v.EscalationPolicy, input) {
			t.Errorf("Request body = %+v, want %+v", v, input)
		}
		w.Write([]byte(`{"escalation_policy": {"name": "foo", "id": "1", "send_ochons_through_level": 2}}`))
	})

	resp, _, err := client.EscalationPolicies.Update("1", input)
	if err != nil {
		t.Fatal(err)
	}

	want := &EscalationPolicy{Name: "foo", ID: "1", SendOchonsThroughLevel: &level}
	if !reflect.DeepEqual(resp, want) {
		t.Errorf("returned \n\n%#v want \n\n%#v", resp, want)
	}
}

// An unset level must be sent as an explicit null so that an update clears it.
func TestEscalationPolicySendOchonsThroughLevelMarshalsNull(t *testing.T) {
	b, err := json.Marshal(&EscalationPolicy{Name: "foo"})
	if err != nil {
		t.Fatal(err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}

	v, ok := m["send_ochons_through_level"]
	if !ok || v != nil {
		t.Errorf("send_ochons_through_level = %v (present: %v), want explicit null", v, ok)
	}
}
