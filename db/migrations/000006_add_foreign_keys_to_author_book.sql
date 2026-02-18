-- +goose Up
ALTER TABLE author_book
    ADD CONSTRAINT fk_author_book_author
        FOREIGN KEY (author_id) REFERENCES author (id)
            ON DELETE CASCADE;

ALTER TABLE author_book
    ADD CONSTRAINT fk_author_book_book
        FOREIGN KEY (book_id) REFERENCES book (id)
            ON DELETE CASCADE;

-- +goose Down
ALTER TABLE author_book
    DROP CONSTRAINT fk_author_book_author;
ALTER TABLE author_book
    DROP CONSTRAINT fk_author_book_book;