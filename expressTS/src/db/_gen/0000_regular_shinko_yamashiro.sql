CREATE TABLE "chirps" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"body" text NOT NULL,
	"user_id" uuid NOT NULL
);
--> statement-breakpoint
CREATE TABLE "refresh_tokens" (
	"token" varchar(64) PRIMARY KEY NOT NULL,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"user_id" uuid NOT NULL,
	"expires_at" timestamp with time zone NOT NULL,
	"revoked_at" timestamp with time zone
);
--> statement-breakpoint
CREATE TABLE "users" (
	"id" uuid PRIMARY KEY DEFAULT uuidv7() NOT NULL,
	"created_at" timestamp with time zone DEFAULT now() NOT NULL,
	"updated_at" timestamp with time zone DEFAULT now() NOT NULL,
	"email" text NOT NULL,
	"pass" text DEFAULT '' NOT NULL,
	"is_chirpy_red" boolean DEFAULT false NOT NULL,
	CONSTRAINT "users_email_unique" UNIQUE("email")
);
--> statement-breakpoint
ALTER TABLE "chirps" ADD CONSTRAINT "chirps_user_id_users_id_fk"
	FOREIGN KEY ("user_id") REFERENCES "public"."users"("id")
	ON DELETE cascade ON UPDATE no action;
--> statement-breakpoint
ALTER TABLE "refresh_tokens" ADD CONSTRAINT "refresh_tokens_user_id_users_id_fk"
	FOREIGN KEY ("user_id") REFERENCES "public"."users"("id")
	ON DELETE cascade ON UPDATE no action;

--> statement-breakpoint
CREATE FUNCTION set_timestamp() RETURNS trigger
	LANGUAGE plpgsql AS
$$BEGIN
	NEW."updated_at" := now();
	RETURN NEW;
END;$$;

--> statement-breakpoint
CREATE TRIGGER "users_set_timestamp" BEFORE UPDATE ON "users"
	FOR EACH ROW EXECUTE PROCEDURE set_timestamp();

--> statement-breakpoint
CREATE TRIGGER "chirps_set_timestamp" BEFORE UPDATE ON "chirps"
	FOR EACH ROW EXECUTE PROCEDURE set_timestamp();

--> statement-breakpoint
CREATE TRIGGER "refresh_tokens_set_timestamp" BEFORE UPDATE ON "refresh_tokens"
	FOR EACH ROW EXECUTE PROCEDURE set_timestamp();
