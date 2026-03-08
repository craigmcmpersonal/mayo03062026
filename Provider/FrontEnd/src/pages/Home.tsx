import {
    IonContent,
    IonPage,
    IonInput,
    IonLabel,
    IonItem,
} from "@ionic/react";
import "./Home.css";

export const Home = () => {
    return (
        <IonPage className="login-ion-page">
            <IonContent className="login-ion-content" scrollY={true}>
                <div className="page-layout">
                    <div className="page-main">
                        {/* ── Header ── */}
                        <header>
                            <img
                                src="https://www.mayoclinic.org/~/media/images/mayologo.png"
                                alt="Mayo Clinic"
                                className="header-logo"
                            />
                        </header>
                        {/* ── Main content ── */}
                        <div className="content">
                            <h1>Create your account</h1>
                            <div className="login-form">
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        First name
                                    </IonLabel>
                                    <IonItem lines="none" className="input-item">
                                        <IonInput
                                            type="text"
                                            id="firstName"
                                            autocomplete="given-name"
                                            aria-label="First name"
                                        />
                                    </IonItem>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Middle name
                                    </IonLabel>
                                    <div className="input-wrapper">
                                        <IonItem lines="none" className="input-item">
                                            <IonInput
                                                type="text"
                                                id="middleName"
                                                autocomplete="additional-name"
                                                aria-label="Middle name"
                                            />
                                        </IonItem>
                                        <span className="input-placeholder">(optional)</span>
                                    </div>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Last name
                                    </IonLabel>
                                    <IonItem lines="none" className="input-item">
                                        <IonInput
                                            type="text"
                                            id="lastName"
                                            autocomplete="family-name"
                                            aria-label="Last name"
                                        />
                                    </IonItem>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Suffix
                                    </IonLabel>
                                    <div className="select-wrapper">
                                        <select
                                            id="suffix"
                                            aria-label="Suffix"
                                            className="select-field"
                                        >
                                            <option value=""></option>
                                            <option value="Jr.">Jr.</option>
                                            <option value="Sr.">Sr.</option>
                                            <option value="II">II</option>
                                            <option value="III">III</option>
                                            <option value="IV">IV</option>
                                        </select>
                                        <span className="select-placeholder">(optional)</span>
                                    </div>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Email
                                    </IonLabel>
                                    <IonItem lines="none" className="input-item">
                                        <IonInput
                                            type="text"
                                            id="email"
                                            autocomplete="email"
                                            aria-label="Email"
                                        />
                                    </IonItem>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Re-enter email
                                    </IonLabel>
                                    <IonItem lines="none" className="input-item">
                                        <IonInput
                                            type="text"
                                            id="reenterEmail"
                                            aria-label="Re-enter email"
                                        />
                                    </IonItem>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Phone country code
                                    </IonLabel>
                                    <select
                                        id="phoneCountryCode"
                                        aria-label="Phone country code"
                                        className="select-field"
                                    >
                                        <option value="+1">United States (+1)</option>
                                        <option value="+44">United Kingdom (+44)</option>
                                        <option value="+91">India (+91)</option>
                                        <option value="+86">China (+86)</option>
                                        <option value="+81">Japan (+81)</option>
                                        <option value="+49">Germany (+49)</option>
                                        <option value="+33">France (+33)</option>
                                        <option value="+61">Australia (+61)</option>
                                        <option value="+52">Mexico (+52)</option>
                                        <option value="+55">Brazil (+55)</option>
                                    </select>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Phone number
                                    </IonLabel>
                                    <IonItem lines="none" className="input-item">
                                        <IonInput
                                            type="text"
                                            id="phoneNumber"
                                            aria-label="Phone number"
                                        />
                                    </IonItem>
                                </div>
                                <div className="entry-item">
                                    <IonLabel className="form-label" position="stacked">
                                        Phone type
                                    </IonLabel>
                                    <select
                                        id="phoneType"
                                        aria-label="Phone type"
                                        className="select-field"
                                    >
                                        <option value=""></option>
                                        <option value="mobile">Mobile</option>
                                        <option value="home">Home</option>
                                        <option value="work">Work</option>
                                    </select>
                                </div>
                                <div className="buttons">
                                    <button
                                        type="button"
                                        id="next"
                                        className="login-btn-primary"
                                    >
                                        Next
                                    </button>
                                </div>
                                <div className="account-help">
                                    <p>
                                        Online support can be found under&nbsp;
                                        <a
                                            href="https://profile.mayoclinic.org/help"
                                            target="_blank"
                                            rel="noreferrer"
                                        >
                                            Signup help
                                        </a>
                                        .
                                    </p>
                                </div>
                            </div>
                        </div>
                        {/* ── Footer ── */}
                        <footer>
                            <div className="row">
                                <ul>
                                    <li>
                                        <a
                                            href="https://www.mayoclinic.org/global"
                                            target="_blank"
                                            rel="noreferrer"
                                        >
                                            Legal restrictions and terms of use applicable to this site
                                        </a>
                                    </li>
                                    <li>Use of this site signifies your agreement to the terms of use.</li>
                                    <li>
                                        © 1998 –&nbsp;{new Date().getFullYear()} Mayo Foundation for Medical
                                        Education and Research. All rights reserved.
                                    </li>
                                </ul>
                            </div>
                        </footer>
                    </div>
                    <div className="blue-panel" />
                </div>
            </IonContent>
        </IonPage>
    );
};
